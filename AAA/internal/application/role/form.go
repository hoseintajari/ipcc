package role

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/validator"
)

type form struct {
	Name        string       `json:"name" validate:"required"`
	ID          string       `json:"id"`
	Permissions []permission `json:"permissions" validate:"required,dive"`
}

type permission struct {
	Name    string   `json:"name" validate:"required"`
	Actions []string `json:"actions" validate:"required"`
}

func (f *form) validate() error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}

	if len(f.Permissions) < 1 {
		return errors.New(errors.PermissionRequired)
	}

	for i := 0; i < len(f.Permissions); i++ {
		if len(f.Permissions[i].Actions) < 1 {
			return errors.New(errors.PermissionActionRequired)
		}
	}

	return nil
}
