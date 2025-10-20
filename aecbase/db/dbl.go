package db

import (
	mylogger "company/ipcc/aecbase/log"
	"context"
	"crypto/tls"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
	"go.mongodb.org/mongo-driver/tag"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// SQLDriver :
type SQLDriver string

var (
	Mysql    SQLDriver = "mysql"
	Postgres SQLDriver = "postgres"
)

type sqlDB struct {
	connection map[string]*gorm.DB
	mock       map[string]sqlmock.Sqlmock
}

// MongoConf :
type MongoConf struct {
	DB           string
	Hosts        []string
	AuthSource   string
	Password     string
	User         string
	AutMechanism string
	HostNames    string
	Options      string
	TLS          struct {
		Enable      bool
		Certificate string
		PrivateKey  string
	}
	ReportTags []Tag
}

// Tag mongodb tags
type Tag struct {
	Key   string `json:"key" yaml:"key" `
	Value string `json:"value" yaml:"value"`
}

// SQLConfig use for sql Connection
type SQLConfig struct {
	Host      string    `json:"host" yaml:"host"`
	Username  string    `json:"username" yaml:"username"`
	Password  string    `json:"password" yaml:"password"`
	Port      string    `json:"port" yaml:"port"`
	SQLDriver SQLDriver `json:"sqlDriver" yaml:"sqlDriver"`
	DBName    string    `json:"dbName" yaml:"dbName"`
	LogPath   string    `json:"logPath" yaml:"logPath"`
}

type mongoConn struct {
	db      *mongo.Database
	options *options.ClientOptions
}

type dbl struct {
	//for write or default operations
	defaultMongoConn *mongoConn
	//for report operations
	reportMongoConn *mongoConn
}

var (
	mongoDB dbl
	sqlDBs  sqlDB
)

// GetDBInstance :
func GetDBInstance(c *mongo.Database) dbl {

	return dbl{defaultMongoConn: &mongoConn{db: c}, reportMongoConn: &mongoConn{db: c}}
}

func (db dbl) DefaultMongoConnection() *mongoConn {
	return db.defaultMongoConn
}

func (db dbl) ReportMongoConnection() *mongoConn {
	return db.reportMongoConn
}

// GetDB return DB Connection
func GetDB() dbl {
	return mongoDB
}

// GetSQLDB return sql DB  Connection
func GetSQLDB(ctx context.Context, dbName string) *gorm.DB {
	return sqlDBs.connection[dbName].WithContext(ctx)
}

// GetSQLMockDB return sql mock DB  Connection
func GetSQLMockDB(dbName string) sqlmock.Sqlmock {
	return sqlDBs.mock[dbName]
}

// MongoConnection connect to mongo
func MongoConnection(mongoConf MongoConf) error {
	opt := options.Client()

	if mongoConf.User != "" && mongoConf.Password != "" {
		opt.SetAuth(options.Credential{
			AuthMechanism:           mongoConf.AutMechanism,
			AuthMechanismProperties: nil,
			Username:                mongoConf.User,
			Password:                mongoConf.Password,
			PasswordSet:             true,
			AuthSource:              mongoConf.AuthSource,
		})
	}

	for _, h := range mongoConf.Hosts {
		opt.ApplyURI(h)

	}
	if mongoConf.TLS.Enable {
		cert, err := tls.X509KeyPair([]byte(mongoConf.TLS.PrivateKey), []byte(mongoConf.TLS.Certificate))
		if err != nil {
			return err
		}
		opt.SetTLSConfig(&tls.Config{Certificates: []tls.Certificate{cert}})
	}
	tagMap := make([]map[string]string, 0)
	for _, t := range mongoConf.ReportTags {
		tagMap = append(tagMap, map[string]string{t.Key: t.Value})
	}

	client, err := mongo.Connect(context.Background(), opt)
	if err != nil {
		return errors.New("connect to mongo : " + err.Error())
	}

	// if err := mongo.Connect(context.Background()); err != nil {
	// 	return errors.New("connect to mongo : " + err.Error())
	// }

	MongoDB := client.Database(mongoConf.DB)
	_, err = MongoDB.ListCollectionNames(context.Background(), bson.M{})
	if err != nil {
		return errors.New("connect to mongo : " + err.Error())
	}

	mongoDB.defaultMongoConn = &mongoConn{MongoDB, opt}

	if len(tagMap) > 0 {
		tagSets := tag.NewTagSetsFromMaps(tagMap)
		opt.SetReadPreference(readpref.Secondary(readpref.WithTagSets(tagSets...)))
	}

	reportClient, err := mongo.Connect(context.Background(), opt)
	if err != nil {
		return errors.New("connect to mongo : " + err.Error())
	}

	reportMongoDB := reportClient.Database(mongoConf.DB)
	_, err = reportMongoDB.ListCollectionNames(context.Background(), bson.M{})
	if err != nil {
		return errors.New("connect to mongo : " + err.Error())
	}

	mongoDB.reportMongoConn = &mongoConn{reportMongoDB, opt}

	go pingMongo()
	return nil

}

// SQLConnection connect to mysql
func SQLConnection(confs []SQLConfig, logPath string) error {
	sqlDBs.connection = make(map[string]*gorm.DB)

	newLogger := logger.New(nil, logger.Config{})
	if logPath != "" {
		f, err := mylogger.CreateLogFile(logPath + "/database")
		if err != nil {
			return fmt.Errorf("error create log file  : %s", err.Error())
		}
		newLogger = logger.New(
			log.New(f, "\r\n", log.LstdFlags), // io writer
			logger.Config{
				SlowThreshold: time.Second,  // Slow SQL threshold
				LogLevel:      logger.Error, // Log level
				Colorful:      true,         // Disable color
			},
		)
	}

	for _, conf := range confs {
		if err := connectToSQLDB(conf, newLogger); err != nil {
			return err
		}
	}

	go ping()
	return nil
}

func connectToSQLDB(conf SQLConfig, newLogger logger.Interface) error {
	switch conf.SQLDriver {
	case Mysql:
		dbURI := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", conf.Username, conf.Password, conf.Host, conf.Port, conf.DBName)
		db, err := gorm.Open(mysql.Open(dbURI), &gorm.Config{Logger: newLogger})
		if err != nil {
			return fmt.Errorf("error in connecting db : " + err.Error())

		}
		sqlDBs.connection[conf.DBName] = db
		return nil
	case Postgres:
		dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable ", conf.Host, conf.Username, conf.Password, conf.DBName, conf.Port)
		db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: newLogger})
		if err != nil {
			return fmt.Errorf("error in connecting db : " + err.Error())

		}
		sqlDBs.connection[conf.DBName] = db
		return nil
	default:
		return errors.New("wrong db driver")
	}

}

// Ping : ping to db
func Ping(dbName string) error {
	d, err := sqlDBs.connection[dbName].DB()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	return d.PingContext(ctx)
}

func ping() {
	for {
		for _, sqlDB := range sqlDBs.connection {
			d, err := sqlDB.DB()
			if err != nil {
				ctx := mylogger.NewContextWithValue(context.Background(), "", "disconnect from DB", "", 500, "", "", mylogger.RepositoryLayerType, "", "", "", "", time.Now())
				mylogger.Error(ctx, err.Error())
				continue
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
			if err := d.PingContext(ctx); err != nil {
				ctx := mylogger.NewContextWithValue(context.Background(), "", "disconnect from DB", "", 500, "", "", mylogger.RepositoryLayerType, "", "", "", "", time.Now())
				mylogger.Error(ctx, err.Error())
			}
			cancel()
		}
		time.Sleep(6 * time.Second)

	}
}

func pingMongo() {
	for {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)

		if err := mongoDB.defaultMongoConn.db.Client().Ping(ctx, readpref.Primary()); err != nil {
			ctx := mylogger.NewContextWithValue(context.Background(), "", "disconnect from Mongo DB", "", 500, "", "", mylogger.RepositoryLayerType, "", "", "", "", time.Now())
			mylogger.Error(ctx, err.Error())
		}
		cancel()

		ctx, cancel = context.WithTimeout(context.Background(), time.Second*3)

		if err := mongoDB.reportMongoConn.db.Client().Ping(ctx, readpref.Primary()); err != nil {
			ctx := mylogger.NewContextWithValue(context.Background(), "", "disconnect from Mongo DB", "", 500, "", "", mylogger.RepositoryLayerType, "", "", "", "", time.Now())
			mylogger.Error(ctx, err.Error())
		}
		cancel()

		time.Sleep(6 * time.Second)

	}
}

func (dbl dbl) MockDB(db *mongo.Database) {
	mongoDB.defaultMongoConn = &mongoConn{db: db}
	mongoDB.reportMongoConn = &mongoConn{db: db}
}

func (sql sqlDB) MockDB(sqlDriver SQLDriver) error {
	for key := range sql.connection {
		db, mock, err := sqlmock.New()
		if err != nil {
			return err
		}
		gormDB, err := connectToMockDB(db, sqlDriver)
		if err != nil {
			return err
		}
		sql.connection[key] = gormDB
		sql.mock[key] = mock
	}
	return nil
}

func connectToMockDB(db *sql.DB, driver SQLDriver) (*gorm.DB, error) {

	switch driver {
	case Mysql:
		db, err := gorm.Open(mysql.New(mysql.Config{Conn: db}), &gorm.Config{})
		return db, err
	case driver:
		db, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{})
		return db, err
	default:
		return nil, errors.New("wrong db driver")
	}
}
