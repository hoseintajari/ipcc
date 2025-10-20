package domain

import (
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/batchcall"
	"company/ipcc/contactCenter/internal/domain/callback"
	"company/ipcc/contactCenter/internal/domain/extension"
	"company/ipcc/contactCenter/internal/domain/gamification"
	"context"

	"github.com/percipia/eslgo"
)

// GetWebRtc return webRtc domain
func GetWebRtc(ctx context.Context) (string, string) {
	return config.Get().CallCenter.WebRTC, config.Get().CallCenter.Context
}

// HandleFS : handle freeswitch event
func HandleFS(event *eslgo.Event) {
	go batchcall.HandleFS(event)
	go callback.HandleFS(event)
	go extension.HandleFS(event)
}

// StartJob :
func StartJob() {

	go callback.StartJob()
	go batchcall.StartJob()
	go gamification.StartJob()
	go extension.StartJob()
}
