package formmaker

import (
	"company/ipcc/aecbase/validator"
)

type formResultList struct {
	From       string `query:"from"`
	To         string `query:"to"`
	Excel      bool   `query:"excel"`
	FormTypeID string `query:"formTypeID" validate:"required"`
}

func (f *formResultList) validate() error {
	return validator.ValidateStruct(f)
}
