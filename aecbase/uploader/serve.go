package uploader

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type requestedFile struct {
	filename         string
	filenameWithSize string
	sizes            string
	ext              string
	checksum         string
	width            int
	height           int
}

// GetFile use for serve file from disk
func GetFile(ctx context.Context, path string) string {
	detail := scrapDetail(path)

	var (
		diskpath string
	)

	file := new(File)

	//if err := db.Where(find).Find(file); err == nil {
	if err := file.loadByCheckSum(ctx, detail.checksum); err == nil {

		diskpath = filepath.Join(
			uploader.UploadPath,
			filepath.Dir(file.Path),
			detail.filenameWithSize,
		)
	}

	if _, err := os.Stat(diskpath); err == nil {
		return diskpath
	}

	return diskpath
}

func scrapDetail(path string) requestedFile {
	var (
		base = filepath.Base(path)
		ext  = filepath.Ext(base)
	)

	slice := strings.Split(strings.Replace(base, ext, "", -1), "*")
	checksum := slice[0]
	filename := fmt.Sprintf("%s%s", checksum, ext)

	detail := requestedFile{
		filenameWithSize: base,
		filename:         filename,
		ext:              ext,
		checksum:         checksum,
	}

	if len(slice) > 1 {
		detail.sizes = strings.Replace(slice[1], ext, "", -1)
	}

	return detail
}
