package core

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/validator"
	"context"
	"strings"
	"time"
)

type voiceInfoForm struct {
	Start             string `query:"start" validate:"required"`
	End               string `query:"end" validate:"required"`
	QueueID           string `query:"queueId"`
	DestinationNumber string `query:"destinationNumber"`
	AgentNumber       string `query:"agentNumber"`
	CallerID          string `query:"callerId"`
	Direction         string `query:"direction"`
	SerialNumber      string `query:"serialNumber"`
	FileName          string `query:"fileName"`
}

func validateDate(date, layout string) (time.Time, error) {
	t, err := time.ParseInLocation(layout, date, time.Local)

	return t, err
}

func validateQueue(queue string) error {
	if strings.TrimSpace(queue) == "" {
		return errors.New(errors.QueueRequired)
	}

	return nil
}

func (f *voiceInfoForm) validate(ctx context.Context) error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}

	_, err := time.Parse("2006-01-02", f.Start)
	if err != nil {
		return err
	}

	_, err = time.Parse("2006-01-02", f.End)
	if err != nil {
		return err
	}

	return nil

}

func validateAgentDrop(extension, spyExtension, uuid string, option uint) error {
	if extension == "" || spyExtension == "" || uuid == "" || option == 0 {
		return errors.New(errors.MissingRequiredParameters)
	}
	return nil
}
