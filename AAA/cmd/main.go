package main

import (
	"company/ipcc/AAA/config"
	"company/ipcc/AAA/internal/application"
	"company/ipcc/AAA/internal/domain"
	"company/ipcc/AAA/internal/integration/grpc/client"
	"company/ipcc/AAA/internal/integration/grpc/server"
	"company/ipcc/aecbase/casbin"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/elastic"
	"company/ipcc/aecbase/jwt"
	"company/ipcc/aecbase/log"
	mymiddleware "company/ipcc/aecbase/middleware"
	"company/ipcc/aecbase/translate"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

var (
	//Version version of service
	Version = "0.0.2"
)

func main() {
	fmt.Println("Version ", Version)
	initLog()
	initDB()
	initTranslation()
	initRedis()
	domain.CreateIndex()
	domain.CreateAdminUsers()
	initCasbin()
	initGRPC()

	initServer()
}

func initLog() {
	conf := config.Get()
	initElasticSearch()

	logConf := &log.Config{
		LogPath:            conf.LogPath,
		LogLevel:           conf.LogLevel,
		LoggerIsDisable:    false,
		ElasticSearchURL:   conf.ElasticSearchURL,
		ElasticSearchIndex: conf.ElasticSearchIndex,
	}
	if err := log.Init(logConf); err != nil {
		panic("error create log file : " + err.Error())
	}
}

func initElasticSearch() {
	conf := config.Get()
	if conf.ElasticSearchIndex == "" || conf.ElasticSearchURL == "" {
		return
	}
	if err := elastic.Connect(&elastic.Config{
		URL:      conf.ElasticSearchURL,
		Index:    conf.ElasticSearchIndex,
		Username: conf.ElasticSearchUsername,
		Password: conf.ElasticSearchPassword,
	}); err != nil {
		panic("error connect to elastic : " + err.Error())
	}

}

func initDB() {
	conf := config.Get()

	mongoConf := &db.MongoConf{
		DB:           conf.Mongo.DB,
		Hosts:        conf.Mongo.Hosts,
		Password:     conf.Mongo.Password,
		User:         conf.Mongo.User,
		AutMechanism: conf.Mongo.AutMechanism,
		HostNames:    conf.Mongo.HostNames,
		Options:      conf.Mongo.Options,
		AuthSource:   conf.Mongo.AuthSource,
		TLS: struct {
			Enable      bool
			Certificate string
			PrivateKey  string
		}(conf.Mongo.TLS),
		ReportTags: conf.MongoReportTag,
	}

	if err := db.MongoConnection(*mongoConf); err != nil {
		panic("error connect to DB : " + err.Error())
	}
}

func initServer() {
	e := echo.New()

	e.Use(mymiddleware.InitContext)
	conf := config.Get()
	jwtConf := &jwt.Config{
		PrivateKey: conf.JWTPrivateKey,
		EncryptKey: conf.EncryptKey,
	}
	e.Use(mymiddleware.CheckUser(conf.AuthHeaderKey, conf.TranslateLangHeaderKey, conf.TranslateDefaultLang, jwtConf))
	loggerConf := accessLog()
	e.Use(log.LoggerWithConfig(loggerConf))
	e.Use(middleware.CORS())

	e.Use(log.RecoverWithConfig(log.DefaultRecoverConfig))
	e.Use(middleware.GzipWithConfig(middleware.GzipConfig{
		Level: 8,
	}))
	gp := e.Group("api/aaa")

	application.Routes(gp)
	e.Logger.Fatal(e.Start(fmt.Sprintf(":%s", config.Get().Port)))
}

func accessLog() log.LoggerConfig {
	cfg := config.Get()

	loggerConf := log.DefaultLoggerConfig
	loggerConf.Format = "\n" + `{ "type":"access log" ,"Method": "${method}" , "Status": "${status}" , "Time": "${time_rfc3339}" , "@timestamp": "${time_stamp}" , "Error": "${error}" , "RemoteIP": "${remote_ip}",` +
		`"Host": "${host}" , "Uri":"${uri}" , "RequestID": "${id}" , "Refer": "${referer}" , "Latency": "${latency}" , "LatencyHuman": "${latency_human}" , ` +
		`"BytesIn": "${bytes_in}" , "BytesOut":"${bytes_out}"  , "UserAgent": "${user_agent}" }` + "\n"
	loggerConf.CustomTimeFormat = "2006/01/02 15:04:05"
	if cfg.LogPath != "" {
		f, err := log.CreateLogFile(cfg.LogPath + "/access")
		if err != nil {
			panic("create rotate file" + err.Error())
		}
		loggerConf.Output = f

	}

	if elastic.GetElastic().IsConnect() {
		loggerConf.Elastic = elastic.GetElastic()
		loggerConf.ElasticIndex = cfg.ElasticSearchIndex

	}

	return loggerConf
}

func initTranslation() {
	cnf := config.Get()

	translateConf := &translate.Config{
		FilePath:            cnf.TranslateFilePath,
		IsDisable:           cnf.TranslateIsDisable,
		DefaultLang:         cnf.TranslateDefaultLang,
		AcceptLangHeaderKey: cnf.TranslateLangHeaderKey,
	}
	if err := translate.Init(translateConf); err != nil {
		panic("error load translate : " + err.Error())
	}
}

func initRedis() {
	conf := config.Get()
	if err := db.ConnectToRedis(conf.Redis); err != nil {
		panic("error connecting to redis : " + err.Error())
	}
}

func initCasbin() {
	rdb, err := db.GETRedisDB("casbin")
	if err != nil {
		panic("error redis db for casbin : " + err.Error())
	}
	if err := casbin.InitCasbin(rdb.Client, db.GetDB().DefaultMongoConnection().ClientOptions(), db.GetDB().DefaultMongoConnection().DBName(), time.NewTicker(time.Minute*10)); err != nil {
		if strings.Contains(err.Error(), "invalid policy rule size: expected 2, got 1, rule:") {
			rule := extractInvalidRule(err.Error())
			if rule == "" {
				panic("error init casbin : " + err.Error())
			}
			removeInvalidRule(rdb.Client, rule)
			err = casbin.InitCasbin(rdb.Client, db.GetDB().DefaultMongoConnection().ClientOptions(), db.GetDB().DefaultMongoConnection().DBName(), time.NewTicker(time.Minute*10))
			if err != nil {
				panic("error reinitializing casbin after removing invalid rule: " + err.Error())
			}
		} else {
			panic("error init casbin : " + err.Error())
		}
	}

	if err := casbin.GetCasbin().LoadPolicy(); err != nil {
		panic("error load policy : " + err.Error())
	}
}

func initGRPC() {
	if err := client.NewClient(); err != nil {
		panic("error grpc client : " + err.Error())
	}

	go server.InitGRPCServer()
}

func extractInvalidRule(errorMessage string) string {
	parts := strings.Split(errorMessage, "rule: [")
	if len(parts) < 2 {
		return ""
	}
	rulePart := parts[1]
	rule := strings.TrimSuffix(rulePart, "]")
	return rule
}

func removeInvalidRule(rdb db.RedisClient, rule string) {
	ctx := context.Background()

	err := rdb.LRem(ctx, "casbin_policy", 0, rule).Err()
	if err != nil {
		fmt.Printf("error removing invalid rule from Redis: %v", err)
	}
}
