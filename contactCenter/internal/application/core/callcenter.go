package core

import (
	"bytes"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/internal/domain/core"
	"context"

	"time"
)

func (f *voiceInfoForm) getCallVoice(ctx context.Context, p *web.Pagination) (*bytes.Buffer, []core.VoiceReport, error) {
	req := new(core.VoiceInfoFilter)
	req.AgentNumber = f.AgentNumber
	req.CallerID = f.CallerID
	req.DestinationNumber = f.DestinationNumber
	req.Direction = f.Direction
	req.QueueID = f.QueueID
	req.FileName = f.FileName
	req.SerialNumber = f.SerialNumber
	req.Start, _ = time.ParseInLocation("2006-01-02", f.Start, time.Local)
	req.End, _ = time.ParseInLocation("2006-01-02", f.End, time.Local)
	req.End = req.End.AddDate(0, 0, 1)

	return req.GetVoiceCall(ctx, p)
}

func getQueueList(ctx context.Context) ([]map[string]interface{}, error) {

	return core.QueueListFromFusion(ctx)
}
