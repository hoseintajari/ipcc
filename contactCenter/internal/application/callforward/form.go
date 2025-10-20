package callforward

import (
	"company/ipcc/aecbase/validator"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type form struct {
	ID          primitive.ObjectID `json:"id"`
	Extension   string             `json:"extension" validate:"required"`
	Name        string             `json:"name" validate:"required"`
	ExtensionID string             `json:"extensionId" validate:"required"`
	Type        string             `json:"type" validate:"required"`
	Blind       bool               `json:"blind"`
}

func (f *form) validate() error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}

	return nil
}
