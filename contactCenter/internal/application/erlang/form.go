package erlang

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/validator"
	"time"
)

type serviceLevel struct {
	AverageHandlingTimeSec int `json:"average_handle_time_sec" validate:"min=1,max=30000"`
	NumberOFCalls          int `json:"number_of_calls" validate:"min=1"`
	NumberOfAgent          int `json:"number_of_agents" `
	PeriodOfTimeMin        int `json:"period_of_time_min" validate:"min=5,max=1500"`
	TargetAnswerTimeSec    int `json:"target_answer_time_sec"  validate:"min=1,max=30000"`
}

type agentCount struct {
	AverageHandlingTimeSec int `json:"average_handle_time_sec" validate:"min=1,max=30000"`
	NumberOFCalls          int `json:"number_of_calls" validate:"min=1"`
	NumberOfAgent          int `json:"number_of_agents" `
	PeriodOfTimeMin        int `json:"period_of_time_min" validate:"min=5,max=1500"`
	TargetAnswerTimeSec    int `json:"target_answer_time_sec"  validate:"min=1,max=30000"`
	AbsencePercent         int `json:"absence_percent" validate:"min=0,max=99"`
	ServiceLevelPercent    int `json:"service_level_percent" validate:"min=1,max=99"`
	MaxOccupancyPercent    int `json:"max_occupancy_percent" validate:"min=0,max=100" `
}

type report struct {
	PeriodOfTimeMin     int      `json:"period_of_time_min" validate:"min=5,max=60"`
	TargetAnswerTimeSec int      `json:"target_answer_time_sec"  validate:"min=1,max=30000"`
	Start               string   `json:"start" validate:"required"`
	End                 string   `json:"end" validate:"required"`
	QueueIDs            []string `json:"queue_ids"`
	FileName            string   `json:"file_name"`
}

func (f *serviceLevel) validate() error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}
	return nil
}

func (f *agentCount) validate() error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}
	return nil
}

func (f report) validate() error {
	if err := validator.ValidateStruct(f); err != nil {
		return err
	}

	if f.PeriodOfTimeMin%5 != 0 {
		return errors.New("period_of_time_min must be divisible by 5")
	}

	_, err := time.Parse("2006-01-02", f.Start)
	if err != nil {
		return errors.New("start must be in format yyyy-mm-dd")
	}

	_, err = time.Parse("2006-01-02", f.End)
	if err != nil {
		return errors.New("end must be in format yyyy-mm-dd")
	}

	return err
}
