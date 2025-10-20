package extension

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/validator"
	"company/ipcc/contactCenter/internal/domain/extension"
	"company/ipcc/contactCenter/internal/domain/recording"
	"time"

	"strconv"

	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type form struct {
	UUID        string `json:"uuid"`
	Extension   string `json:"extension" validate:"required"`
	Password    string `json:"password"`
	CallTimeout string `json:"callTimeout" validate:"required"`
	HoldMusic   string `json:"holdMusic"`
	Enabled     string `json:"enabled"`
	Description string `json:"description"`
}

type historyList struct {
	Start    string `query:"start" validate:"required"`
	End      string `query:"end" validate:"required"`
	UserID   string `query:"userId"`
	FileName string `query:"fileName"`
	Type     string `query:"type"`
}

type doBusyForm struct {
	Reason   string `json:"reason" validate:"required"`
	ReasonID string `json:"reasonId" validate:"required"`
	Type     string `json:"type" validate:"required"`
}

type doBusyFormByAdmin struct {
	Reason        string `json:"reason" validate:"required"`
	ReasonID      string `json:"reasonId" validate:"required"`
	Type          string `json:"type" validate:"required"`
	UserExtension string `json:"userExtension" validate:"required"`
}

type reasonForm struct {
	Value string             `json:"value" validate:"required"`
	ID    primitive.ObjectID `json:"id"`
	Type  string             `json:"type" validate:"required"`
}

func restExtension(e *extension.Extension) echo.Map {
	return echo.Map{
		"uuid":      e.UUID,
		"extension": e.Extension,
		// "password":    e.Password,
		"callTimeout":  e.CallTimeout,
		"holdMusic":    e.HoldMusic,
		"enabled":      e.Enabled,
		"description":  e.Description,
		"holdMusicObj": restOfRecording(e.HoldMusicObj),
	}
}

func restOfRecording(r recording.Recording) echo.Map {
	return echo.Map{
		"uuid":                  r.UUID,
		"recording_name":        r.RecordingName,
		"recording_description": r.RecordingDescription,
		"full_path":             r.FullPath,
		"play_voice_path":       r.PlayVoicePath,
	}
}

func restOfHistory(us *extension.UserStatusHistory) echo.Map {
	duration := us.Duration
	if duration == 0 && !us.Start.IsZero() {
		duration = int(time.Since(us.Start).Seconds())
	}
	return echo.Map{
		"id":          us.ID,
		"userId":      us.UserID,
		"fullName":    us.FullName,
		"reason":      us.Reason,
		"start":       us.Start,
		"end":         us.End,
		"duration":    duration,
		"type":        us.Type,
		"requestTime": us.RequestTime,
	}
}

func restOfHistories(uss *extension.UserStatusHistories) []echo.Map {
	resp := make([]echo.Map, 0)

	for _, u := range *uss {
		resp = append(resp, restOfHistory(&u))
	}

	return resp
}

func restOfReason(r extension.Reason) echo.Map {
	return echo.Map{
		"id":        r.ID,
		"value":     r.Value,
		"createdAt": r.CreatedAt,
		"type":      r.Type,
	}
}

func restOfReasons(rs extension.Reasons) []echo.Map {
	resp := make([]echo.Map, 0)

	for _, u := range rs {
		resp = append(resp, restOfReason(u))
	}

	return resp
}

func (f *form) validate() error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}

	if f.UUID == "" && f.Password == "" {
		return errors.New(errors.PasswordRequired)
	}

	tmp, _ := strconv.Atoi(f.Extension)
	if tmp < 1000 || tmp > 9999 {
		return errors.New(errors.ExtensionOutOfRange)
	}

	tmp, _ = strconv.Atoi(f.CallTimeout)
	if tmp < 5 {
		return errors.New(errors.TimeoutMinimumViolation)
	}
	return nil
}

func (f *doBusyForm) validate() error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}
	return nil

}

func (f *doBusyFormByAdmin) validate() error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}
	return nil

}

func (f *reasonForm) validate() error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}
	return nil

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
