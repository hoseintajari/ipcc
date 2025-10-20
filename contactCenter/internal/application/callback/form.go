package callback

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/validator"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type form struct {
	ID            primitive.ObjectID `json:"id"`
	StartWorkTime string             `json:"startWorkTime" validate:"required"`
	EndWorkTime   string             `json:"endWorkTime" validate:"required"`
	Enable        bool               `json:"enable"`
	QueueIDs      []string           `json:"queueIds"`
}

func (f *form) validate() error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}

	_, err := time.Parse("15:04", f.StartWorkTime)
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
	return nil
}
