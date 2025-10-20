package healthcheck

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/elastic"
	"company/ipcc/aecbase/freeswitch"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/integration/grpc/client"
	"context"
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
	wg.Add(8)
	go func() {
		resp.Set("DefaultMongo", defaultMongo())
		wg.Done()
	}()
	go func() {
		resp.Set("ReportMongo", reportMongo())
		wg.Done()
	}()

	go func() {
		resp.Set("Redis", redisDB())
		wg.Done()
	}()

	go func() {
		resp.Set("FusionDB", fusionDB())
		wg.Done()
	}()

	go func() {
		resp.Set("FreeSwitchDB", freeSwitchDB())
		wg.Done()
	}()
	go func() {
		resp.Set("FSCLI", fscli())
		wg.Done()
	}()

	go func() {
		if elastic.GetElastic().IsConnect() {
			resp.Set("Elastic", elasticHealthCheck())
		}
		wg.Done()
	}()

	go func() {
		resp.Set("AAAGRPC", grpcClientHealthCheck())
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

func fusionDB() HealthCheck {
	t := time.Now()
	err := db.Ping(config.Get().FusionDB.DBName)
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

func freeSwitchDB() HealthCheck {
	t := time.Now()
	err := db.Ping(config.Get().FreeSwitchDB.DBName)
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

func fscli() HealthCheck {
	t := time.Now()

	err := freeswitch.GetConnection().Ping()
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

func grpcClientHealthCheck() HealthCheck {
	t := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	err := client.HealthCheck(ctx, nil)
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
