package recording

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/validator"

	"mime/multipart"
	"path/filepath"
)

type form struct {
	UUID                 string `form:"uuid"`
	RecordingName        string `form:"recording_name" validate:"required"`
	RecordingDescription string `form:"recording_description"`
}

func (f *form) validate(file *multipart.FileHeader) error {
	if file != nil {
		ext := filepath.Ext(file.Filename)
		if ext != ".wav" && ext != ".mp3" && ext != ".ogg" {
			return errors.New(errors.NotAllowedFileExtension)
		}
	}
	return validator.ValidateStruct(f)
}
