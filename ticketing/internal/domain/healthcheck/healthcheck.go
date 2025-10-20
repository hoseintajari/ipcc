package healthcheck

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/elastic"
	"company/ipcc/ticketing/internal/domain/ticket"
	"sync"
	"time"

	cmap "github.com/orcaman/concurrent-map"
)

// HealthCheck :
type HealthCheck struct {
	Error   string `json:"Error"`
	IsUp    bool   `json:"IsUp"`
	Latency int64  `json:"latency"`
}

// GetHealthCheck :
func GetHealthCheck() any {
	wg := sync.WaitGroup{}
	resp := cmap.New()
	wg.Add(5)
	go func() {
		resp.Set("DefaultMongo", defaultMongo())
		wg.Done()
	}()
	go func() {
		resp.Set("ReportMongo", reportMongo())
		wg.Done()
	}()

	go func() {
		resp.Set("Jira", jira())
		wg.Done()
	}()

	go func() {
		resp.Set("Redis", redisDB())
		wg.Done()
	}()

	go func() {
		if elastic.GetElastic().IsConnect() {
			resp.Set("Elastic", elasticHealthCheck())
		}
		wg.Done()
	}()

	wg.Wait()

	return resp
}

func defaultMongo() HealthCheck {
	t := time.Now()
	err := db.GetDB().DefaultMongoConnection().Ping()
	diff := time.Since(t)
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}
	return HealthCheck{
		Error:   errMsg,
		IsUp:    errMsg == "",
		Latency: diff.Milliseconds(),
	}
}

func reportMongo() HealthCheck {
	t := time.Now()
	err := db.GetDB().ReportMongoConnection().Ping()
	diff := time.Since(t)
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}
	return HealthCheck{
		Error:   errMsg,
		IsUp:    errMsg == "",
		Latency: diff.Milliseconds(),
	}
}

func jira() HealthCheck {
	t := time.Now()
	err := ticket.Ping()
	diff := time.Since(t)
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}
	return HealthCheck{
		Error:   errMsg,
		IsUp:    errMsg == "",
		Latency: diff.Milliseconds(),
	}
}

func elasticHealthCheck() HealthCheck {
	t := time.Now()
	err := elastic.GetElastic().Ping()
	diff := time.Since(t)
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}
	return HealthCheck{
		Error:   errMsg,
		IsUp:    errMsg == "",
		Latency: diff.Milliseconds(),
	}
}

func redisDB() HealthCheck {
	t := time.Now()
	err := db.PingRedis()
	diff := time.Since(t)
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}
	return HealthCheck{
		Error:   errMsg,
		IsUp:    errMsg == "",
		Latency: diff.Milliseconds(),
	}
}
