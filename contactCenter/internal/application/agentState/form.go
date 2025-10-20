package agentstate

import (
	"company/ipcc/aecbase/validator"
	"time"
)

type historyList struct {
	Start    string `query:"start" validate:"required"`
	End      string `query:"end" validate:"required"`
	UserID   string `query:"userId"`
	FileName string `query:"fileName"`
}

func (f *historyList) validate() error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}

	_, err := time.Parse("2006-01-02 15:04", f.Start)
	if err != nil {
		return err
	}
	_, err = time.Parse("2006-01-02 15:04", f.End)
	if err != nil {
		return err
	}
	return nil

}
