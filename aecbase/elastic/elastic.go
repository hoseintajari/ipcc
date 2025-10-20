package elastic

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/olivere/elastic/v7"
)

// Config :
type Config struct {
	URL      string
	Username string
	Password string
	Index    string
}

// ElasticConn :
type ElasticConn struct {
	client *elastic.Client
	url    string
	index  string
}

var (
	conn *ElasticConn
)

// Connect connect to elastic
func Connect(conf *Config) error {
	conn = new(ElasticConn)
	conn.url = conf.URL
	conn.index = conf.Index
	if conf.Username != "" && conf.Password != "" {
		tmp, err := elastic.NewClient(elastic.SetSniff(false), elastic.SetHealthcheck(true), elastic.SetURL(conf.URL), elastic.SetBasicAuth(conf.Username, conf.Password))
		if err != nil {
			return fmt.Errorf("error connecting to elasticsearch : %s", err.Error())
		}
		conn.client = tmp

		return nil
	}
	tmp, err := elastic.NewClient(elastic.SetSniff(false), elastic.SetURL(conf.URL))

	if err != nil {
		return fmt.Errorf("error connecting to elasticsearch : " + err.Error())
	}

	conn.client = tmp
	return nil
}

// GetElastic return elastic Connection
func GetElastic() *ElasticConn {
	return conn
}

// Ping :
func (conn *ElasticConn) Ping() error {

	if conn == nil || conn.client == nil {
		return errors.New("elastic has not connection")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	res, code, err := conn.client.Ping(conn.url).Do(ctx)
	cancel()
	if err != nil {
		return err
	}
	if code != 200 {
		return fmt.Errorf("%s %d", "expected status code 200 but got ", code)
	}

	if res == nil {
		return fmt.Errorf("expected to return result, got: %v", res)
	}

	return nil
}

// IsConnect :
func (conn *ElasticConn) IsConnect() bool {
	if conn == nil || conn.client == nil {
		return false
	}
	return conn.client.IsRunning()
}

func (conn *ElasticConn) Write(body interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, err := conn.client.Index().
		Index(conn.index).
		BodyJson(body).
		Do(ctx)

	return err

}
