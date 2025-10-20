package queue

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/validator"
	"strconv"
)

type form struct {
	ID                          string     `json:"id"`
	QueueName                   string     `json:"queueName" validate:"required"`
	QueueExtension              string     `json:"queueExtension" validate:"required"`
	QueueStrategy               string     `json:"queueStrategy" validate:"required"`
	QueueGreeting               string     `json:"queueGreeting"`
	QueueMohSound               string     `json:"queueMohSound"  validate:"required"`
	QueueMaxWaitTime            int        `json:"queueMaxWaitTime" validate:"min=10,max=1000"`
	QueueMaxWaitTimeWithNoAgent int        `json:"queueMaxWaitTimeWithNoAgent" validate:"min=10,max=1000"`
	QueueCCExitKeys             string     `json:"queueCCExitKeys"`
	QueueExtraConfig            string     `json:"queueExtraConfig"`
	OutboundCallNumber          string     `json:"outboundCallNumber" validate:"required"`
	Tiers                       []tierForm `json:"Tiers" validate:"dive"`
}

type tierForm struct {
	AgentUUID string `json:"agentUUID" validate:"required"`
	AgentName string `json:"agentName" validate:"required"`
	Level     uint   `json:"level" validate:"max=10000"`
	Position  uint   `json:"position" validate:"max=10000"`
}

type ivrForm struct {
	ID                  string          `json:"id"`
	IVRMenuName         string          `json:"ivrMenuName" validate:"required"`
	IVRMenuExtension    string          `json:"ivrMenuExtension" validate:"required"`
	IVRMenuGreetLong    string          `json:"ivrMenuGreetLong" validate:"required"`
	IVRMenuGreetShort   string          `json:"ivrMenuGreetShort"`
	IVRMenuInvalidSound string          `json:"ivrMenuInvalidSound" validate:"required" `
	IVRMenuTimeout      int             `json:"ivrMenuTimeout" validate:"min=5,max=10000"`
	IVRMenuDescription  string          `json:"ivrMenuDescription"`
	Options             []ivrOptionForm `json:"options" validate:"dive"`
}

type ivrOptionForm struct {
	Extension string `json:"extension" validate:"required"`
	Digit     string `json:"digit" validate:"required"`
	Type      string `json:"type" validate:"required"`
}

func (f *form) validate() error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}

	ex, _ := strconv.Atoi(f.QueueExtension)
	if ex < 500 || ex > 1000 {
		return errors.New(errors.QueueOutOfRange)
	}

	return nil

}

func (f *ivrForm) validate() error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}

	ex, _ := strconv.Atoi(f.IVRMenuExtension)
	if ex < 100 || ex > 499 {
		return errors.New(errors.IvrExtensionOutOfRange)
	}

	return nil

}
