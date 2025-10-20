package command

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/freeswitch"
	"company/ipcc/aecbase/log"
	"context"
	"net/textproto"
	"strings"
	"time"

	"github.com/percipia/eslgo"
	"github.com/percipia/eslgo/command"
)

// CMD2Dict :
func CMD2Dict(ctx context.Context, cmd, arg, spliter string, background bool) ([]map[string]string, error) {
	newctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(15*time.Second))
	defer cancel()
	resp, err := freeswitch.GetConnection().SendCommand(newctx, command.API{Command: cmd, Arguments: arg, Background: background})
	// e, err := callCenterConn.Execute(cmd, arg, false)
	if err != nil {
		ctx = log.SetRequestBodyToLoggerContext(ctx, cmd+" "+arg)
		log.Error(ctx, "error get response : "+err.Error())
		return nil, errors.NewErrorf("error get  info: %v", err)
	}

	if !respIsOk(resp) {
		ctx = log.SetRequestBodyToLoggerContext(ctx, cmd+" "+arg)
		ctx = log.SetResponseBodyToLoggerContext(ctx, resp.String())
		log.Error(ctx, "response is not ok")
		return nil, errors.NewErrorf("error get  info")
	}

	inputStr := string(resp.Body)

	keys := extractKeys(inputStr, spliter)
	values := extractValues(inputStr, spliter)
	list := assignKeyValues(keys, values)
	return list, nil
}

func extractKeys(inputStr, spliter string) []string {
	keys := strings.Split(strings.Split(inputStr, "\n")[0], spliter)
	return keys
}

func extractValues(inputStr, spliter string) [][]string {
	var listOfValues []string
	strs := strings.Split(inputStr, "\n")
	if len(strs) > 3 {
		listOfValues = strs[1 : len(strings.Split(inputStr, "\n"))-2]
	}
	var values [][]string
	for _, item := range listOfValues {
		if item == "" {
			continue
		}
		values = append(values, strings.Split(item, spliter))
	}
	return values
}

func assignKeyValues(keys []string, values [][]string) []map[string]string {
	var listOfDicts []map[string]string
	template := make(map[string]string)
	for _, value := range values {
		for keyIndex, key := range keys {
			template[key] = value[keyIndex]
		}
		listOfDicts = append(listOfDicts, template)
		template = make(map[string]string)
	}
	return listOfDicts
}

// respIsOk Helper to check response status, uses the Reply-Text header primarily. Calls GetReply internally
func respIsOk(r *eslgo.RawResponse) bool {
	if strings.Contains(r.String(), "+OK") || strings.Contains(r.String(), "total.") {
		return true
	}

	return false
}

// RunCommand run command and return error if any
func RunCommand(ctx context.Context, cmd, arg string) error {
	newctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(15*time.Second))
	defer cancel()

	resp, err := freeswitch.GetConnection().SendCommand(newctx, command.API{Command: cmd, Arguments: arg, Background: false})
	if err != nil {
		ctx = log.SetRequestBodyToLoggerContext(ctx, cmd+" "+arg)
		log.Error(ctx, "error get response : "+err.Error())
		return errors.NewErrorf("error run command: %v", err)
	}

	if !respIsOk(resp) {
		ctx = log.SetRequestBodyToLoggerContext(ctx, cmd+" "+arg)
		ctx = log.SetResponseBodyToLoggerContext(ctx, resp.String())
		log.Error(ctx, "response is not ok")
		return errors.NewErrorf(string(resp.Body))
	}
	return nil
}

// SendEvent send event to fs cli
func SendEvent(ctx context.Context, headers map[string]string, eventName string) error {
	cmd := command.SendEvent{
		Name:    eventName,
		Headers: make(textproto.MIMEHeader),
	}
	for key, value := range headers {
		cmd.Headers.Add(key, value)
	}
	resp, err := freeswitch.GetConnection().SendCommand(ctx, &cmd)
	if err != nil {
		return err
	}

	if !respIsOk(resp) {
		ctx = log.SetRequestBodyToLoggerContext(ctx, cmd.BuildMessage())
		ctx = log.SetResponseBodyToLoggerContext(ctx, resp.String())
		log.Error(ctx, "response is not ok")
		return errors.NewErrorf("error get  info")
	}
	return nil
}

// GetVarValue :
func GetVarValue(ctx context.Context, cmd, arg string) (string, error) {
	newctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(15*time.Second))
	defer cancel()
	resp, err := freeswitch.GetConnection().SendCommand(newctx, command.API{Command: cmd, Arguments: arg, Background: false})
	if err != nil {
		ctx = log.SetRequestBodyToLoggerContext(ctx, cmd+" "+arg)
		log.Error(ctx, "error get response : "+err.Error())
		return "", errors.NewErrorf("error get  info: %v", err)
	}

	if respHasError(resp) {
		ctx = log.SetRequestBodyToLoggerContext(ctx, cmd+" "+arg)
		ctx = log.SetResponseBodyToLoggerContext(ctx, resp.String())
		log.Error(ctx, "response is not ok")
		return "", errors.NewErrorf("error get  info")
	}

	return strings.ReplaceAll(string(resp.Body), "\n", ""), nil

}

// respHasError Helper to check response status, uses the Reply-Text header primarily. Calls GetReply internally
func respHasError(r *eslgo.RawResponse) bool {
	if strings.Contains(string(r.Body), "-ERR") {
		return true
	}

	return false
}
