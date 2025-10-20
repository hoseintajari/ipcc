// Package screenRecording provides functionalities for validating and handling screen recording files.

package screenRecording

import (
	"company/ipcc/aecbase/errors"
	"net/http"
	"path/filepath"
)

// validate validates the uploaded screen recording file.
func validate(file []byte) error {
	if file == nil {
		return nil
	}

	contentType := http.DetectContentType(file)

	if contentType != "application/octet-stream" {
		return errors.New("file type not allowed!")
	}

	return nil
}

// validatePath validates the file path of a screen recording file.
func validatePath(path string) error {
	if path == "" {
		return errors.New("file path is empty")
	}

	// Get file extension
	ext := filepath.Ext(path)

	// Check if file extension is one of the allowed formats
	switch ext {
	case ".mp4", ".mov", ".avi", ".webm":
		return nil
	default:
		return errors.New("file extension not allowed")
	}
}
