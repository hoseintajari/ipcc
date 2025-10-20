package core

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/freeswitch"
	"company/ipcc/aecbase/jwt"
	"company/ipcc/aecbase/log"
	"company/ipcc/contactCenter/internal/domain/longpolling"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/percipia/eslgo/command"
)

type HangupCallLongPolling struct {
	Agent string `json:"agent"`
}

// UnmarshalBinary implements the encoding.BinaryUnmarshaler interface
func (h *HangupCallLongPolling) UnmarshalBinary(data []byte) error {
	return json.Unmarshal(data, h)
}

func HangupTheCall(ctx context.Context, sessionUUID, userExtension string) error {
	admin := ctx.Value("user-token").(*jwt.UserToken)
	extensionNumber := admin.Properties["extensionNumber"]
	cmd := "uuid_setvar " + sessionUUID + " call_hangup_by " + extensionNumber

	resp, err := freeswitch.GetConnection().SendCommand(ctx, command.API{Command: cmd})
	if err != nil {
		return errors.NewByError(err)
	}

	if !strings.Contains(string(resp.String()), "+OK") {
		return errors.NewErrorf("error in callcenter : %s", string(resp.String()))
	}

	hangupCmd := "uuid_kill " + sessionUUID + " NORMAL_CLEARING"
	hangupResp, err := freeswitch.GetConnection().SendCommand(ctx, command.API{Command: hangupCmd})
	if err != nil {
		return errors.NewByError(err)
	}

	if !strings.Contains(string(hangupResp.String()), "+OK") {
		return fmt.Errorf("error in hangup call: %s", string(hangupResp.String()))
	}

	newCTX := log.CopyContextVal(context.Background(), ctx)

	go writeDataIntoPolling(newCTX, admin, userExtension)

	return nil
}

func writeDataIntoPolling(ctx context.Context, admin *jwt.UserToken, userExtension string) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	h := new(HangupCallLongPolling)
	h.Agent = admin.Fullname

	body := map[string]HangupCallLongPolling{"hangup": *h}
	b, _ := json.Marshal(body)

	if err := longpolling.SetData(ctx, userExtension, b); err != nil {
		ctx = log.SetRequestBodyToLoggerContext(ctx, body)
		ctx = log.SetResponseBodyToLoggerContext(ctx, "error in publishing long polling data ")
		log.Error(ctx, err.Error())
		return
	}

}
