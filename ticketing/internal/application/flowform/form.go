package flowform

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/validator"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type form struct {
	ID        primitive.ObjectID `json:"id"`
	IssueType string             `json:"issueTypeId" form:"issueTypeId" validate:"required"`
	Status    string             `json:"status" from:"status" validate:"required"`
	StatusID  string             `json:"statusId" from:"statusId" validate:"required"`
	Forms     []Form             `json:"forms" form:"forms" `
}

// Form :
type Form struct {
	Code string `json:"code" form:"code" validate:"required"`
	Name string `json:"name" form:"name" validate:"required"`
}

func (f *form) validate() error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}

	if len(f.Forms) == 0 {
		return errors.New(errors.RequiredForm)
	}

	return nil
}

func validateID(idStr string) (primitive.ObjectID, error) {
	return primitive.ObjectIDFromHex(idStr)
}
