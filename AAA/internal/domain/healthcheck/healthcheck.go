package healthcheck

import (
	"company/ipcc/AAA/internal/integration/grpc/client"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/elastic"
	"context"
	"time"
)

// HealthCheck : HealthCheck struct
type HealthCheck struct {
	Error   string `json:"error"`
	IsUp    bool   `json:"isUp"`
	Latency int64  `json:"latency"`
}

// GetHealthCheck :
func GetHealthCheck() map[string]HealthCheck {
	resp := make(map[string]HealthCheck)
	t := time.Now()
	err := db.GetDB().DefaultMongoConnection().Ping()
	diff := time.Since(t)
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}
	resp["DefaultMongo"] = HealthCheck{
		Error:   errMsg,
		IsUp:    errMsg == "",
		Latency: diff.Milliseconds(),
	}
	t = time.Now()
	err = db.GetDB().ReportMongoConnection().Ping()
	diff = time.Since(t)
	errMsg = ""
	if err != nil {
		errMsg = err.Error()
	}
	resp["ReportMongo"] = HealthCheck{
		Error:   errMsg,
		IsUp:    errMsg == "",
		Latency: diff.Milliseconds(),
	}

	if elastic.GetElastic().IsConnect() {
		resp["Elastic"] = elasticHealthCheck()
	}

	resp["ContactCenterGRPC"] = grpcClientHealthCheck()

	t = time.Now()
	err = db.PingRedis()
	diff = time.Since(t)
	errMsg = ""
	if err != nil {
		errMsg = err.Error()
	}
	resp["Redis"] = HealthCheck{
		Error:   errMsg,
		IsUp:    errMsg == "",
		Latency: diff.Milliseconds(),
	}

	return resp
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
