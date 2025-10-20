package batchcall

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/validator"

	"time"
)

type form struct {
	ID             string `form:"id"`
	StartTime      string `form:"startTime" validate:"required"`
	Retry          int    `form:"retry" validate:"min=1,max=4"`
	StartWorkTime  string `form:"startWorkTime" validate:"required"`
	EndWorkTime    string `form:"endWorkTime" validate:"required"`
	IsCustomerWait bool   `form:"isCustomerWait"`
	QueueID        string `form:"queueId" validate:"required"`
	Enable         bool   `form:"enable"`
	Name           string `form:"name" validate:"required"`
}

func (f form) validate() error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}

	start, err := time.Parse("2006-01-02", f.StartTime)
	if err != nil {
		return err
	}
	if time.Now().After(start.AddDate(0, 0, 1)) {
		return errors.New(errors.StartTimeFuture)
	}
	_, err = time.Parse("15:04", f.StartWorkTime)
	if err != nil {
		return err
	}
	_, err = time.Parse("15:04", f.EndWorkTime)
	if err != nil {
		return err
	}

	if f.StartWorkTime >= f.EndWorkTime {
		return errors.New(errors.StartEndTimeRelation)
	}

	if f.ID != "" {
		_, err := validator.ValidatePrimitiveID(f.ID)
		if err != nil {
			return err
		}
	}
	return nil
}
