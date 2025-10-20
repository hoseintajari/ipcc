package webrtc

import (
	"company/ipcc/contactCenter/internal/domain"
	"company/ipcc/contactCenter/internal/domain/webrtc"
	"context"
)

func getWebrtc(ctx context.Context) (string, string) {
	return domain.GetWebRtc(ctx)
}

func getSerialNumber(ctx context.Context, dest string) (string, error) {
	return webrtc.GetSerialNumber(ctx, dest)
}

func hold(ctx context.Context, hold bool) error {
	return webrtc.HoldCall(ctx, hold)
}

func transferCallOut(ctx context.Context) error {
	return webrtc.TransferOut(ctx)
}
