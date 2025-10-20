package webrtc

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/jwt"
	calldata "company/ipcc/contactCenter/internal/domain/callData"
	"company/ipcc/contactCenter/internal/domain/command"
	"context"
	"fmt"
	"regexp"
	"strings"
)

// HoldCall hold or un hold call
func HoldCall(ctx context.Context, hold bool) error {
	token := ctx.Value("user-token")
	userToken, ok := token.(*jwt.UserToken)
	if !ok {
		return errors.New(errors.Unauthorized)
	}
	extensionNumber := userToken.Properties["extensionNumber"]

	cmd := fmt.Sprintf("show calls ")

	resp, err := command.CMD2Dict(ctx, cmd, "", ",", false)

	if err != nil {
		return err
	}
	uuid := ""
	for _, r := range resp {
		for _, v := range r {
			if strings.Contains(v, extensionNumber) {
				uuid = r["uuid"]
			}
		}
	}

	if uuid == "" {
		return errors.New(errors.CallNotFound)
	}

	cmd = "uuid_hold "
	cmd += " " + uuid

	c := &calldata.CallData{
		Count: 1,
		Type:  calldata.HoldCall,
	}

	_, err = command.CMD2Dict(ctx, cmd, "", ",", false)
	if err == nil {
		go c.Insert(ctx, "")
		return nil
	}

	cmd = "uuid_hold off "
	cmd += " " + uuid

	_, err = command.CMD2Dict(ctx, cmd, "", ",", false)

	return err
}

// GetSerialNumber return call serial number
func GetSerialNumber(ctx context.Context, dest string) (string, error) {
	token := ctx.Value("user-token")
	userToken, ok := token.(*jwt.UserToken)
	if !ok {
		return "", errors.New(errors.Unauthorized)
	}
	extensionNumber := userToken.Properties["extensionNumber"]

	cmd := fmt.Sprintf("show calls ")

	resp, err := command.CMD2Dict(ctx, cmd, "", ",", false)
	if err != nil {
		return "", err
	}

	uuid := ""
	for i := 0; i < len(resp); i++ {
		for _, v := range resp[i] {
			if strings.Contains(v, extensionNumber) || strings.Contains(v, dest) {
				uuid = resp[i]["uuid"]
				cmd = fmt.Sprintf("uuid_getvar %s unique_id", uuid)
				serialNumber, err := command.GetVarValue(ctx, cmd, "")
				if err != nil {
					return "", err
				}
				if isMatchUniqueID(serialNumber) {
					return serialNumber, nil
				}

			}
		}
	}

	return "", nil
}

func isMatchUniqueID(serialNumber string) bool {
	pattern := `^\d{8}-\d+$`

	// Compile the regular expression
	regex := regexp.MustCompile(pattern)

	return regex.MatchString(serialNumber)

}

// just add counter to transfer out
func TransferOut(ctx context.Context) error {
	c := &calldata.CallData{
		Count: 1,
		Type:  calldata.TransferToOut,
	}

	c.Insert(ctx, "")
	return nil
}
