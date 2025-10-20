package uploader

import (
	"bytes"
	"context"
	"crypto/md5"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gabriel-vasile/mimetype"
	"github.com/labstack/echo/v4"
)

var (
	forbiddenChr = []string{"%", ";", "?", ">", "<", "/", "|", "*", ":"}
)

const (
	maxBodySize = int64(10 * 1000 * 1096) // ~10MB
)

// Upload upload files
func Upload(c echo.Context, field string) ([]File, error) {
	req := c.Request()
	if err := req.ParseMultipartForm(maxBodySize); err != nil {
		return nil, err
	}

	filesHdr, ok := req.MultipartForm.File[field]
	if !ok {
		return nil, fmt.Errorf("couldn't find files for field %q in request", field)
	}

	files := make([]File, 0)
	for _, fileHdr := range filesHdr {
		file, err := upload(c.Request().Context(), fileHdr)
		if err != nil {
			return files, err
		}
		files = append(files, *file)
	}

	return files, nil
}

func upload(ctx context.Context, fileHdr *multipart.FileHeader) (*File, error) {

	src, err := fileHdr.Open()
	if err != nil {
		return nil, err
	}
	checksum := md5sum(src)
	out := bytes.NewBuffer(nil)
	_, err = io.Copy(out, src)
	if err != nil {
		return nil, err
	}

	fileTyp, err := isSupportedFile(fileHdr, out.Bytes())
	if err != nil {
		return nil, err
	}

	defer src.Close()

	filename := fmt.Sprintf("%s%s", checksum, filepath.Ext(fileHdr.Filename))

	dupfile, isDup := checkDuplicateFile(ctx, filename)
	if isDup {
		return dupfile, nil
	}

	dirPath := determineDirPath()
	mkDiskDirAll(dirPath)

	filePath := filepath.Join(dirPath, filename)
	diskFilePath := filepath.Join(uploader.UploadPath, filePath)

	dst, err := os.Create(diskFilePath)
	if err != nil {
		return nil, err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, out); err != nil {
		return nil, err
	}

	fi := &File{
		Name:         filename,
		OriginalName: fileHdr.Filename,
		Path:         filePath,
		Format:       fileTyp,
		CheckSum:     checksum,
	}

	if err := fi.save(ctx); err != nil {
		return fi, err
	}

	return fi, nil
}

func md5sum(src io.ReadSeeker) string {
	defer src.Seek(0, 0) // to be on safe side.
	hsh := md5.New()
	if _, err := io.Copy(hsh, src); err != nil {
		log.Println(err)
	}
	return fmt.Sprintf("%x", hsh.Sum(nil))
}

func isSupportedFile(fileHdr *multipart.FileHeader, buff []byte) (format string, err error) {

	if fileHdr.Size > uploader.maxUploadFileSize {
		return "", errors.New("file is too big")
	}

	if err := validateExtension(fileHdr); err != nil {
		return "", err
	}

	fileHdr.Filename = fixFilename(fileHdr.Filename)

	format, err = fileFormat(filepath.Ext(fileHdr.Filename), buff)
	if err != nil {
		return "", err
	}

	return format, nil
}

func fixFilename(filename string) string {
	filename = strings.ToLower(filename)

	for _, chr := range forbiddenChr {
		filename = strings.Replace(filename, chr, "-", -1)
	}

	return filename
}

func determineDirPath() string {
	return filepath.Join(time.Now().Format("200601")) // fallback
}

// validateExtension checks whether file extension matches with its mimetype
func validateExtension(fileHdr *multipart.FileHeader) error {
	ext := filepath.Ext(fileHdr.Filename)
	ext = strings.ToLower(strings.Replace(ext, ".", "", -1))
	// JPEG file extensions can be both "jpeg" and "jpg".
	if ext == "jpeg" {
		ext = "jpg"
	}
	// TAR.GZ file extensions are treated as "gz".
	if ext == "targz" {
		ext = "gz"
	}

	reader, err := fileHdr.Open()
	if err != nil {
		return err
	}
	defer reader.Close()

	return nil
}

func fileFormat(ext string, buff []byte) (format string, err error) {
	switch {
	case isBinary(ext):
		return "", errors.New("forbidden file format")
	case !isValidMIM(buff, ext):
		return "", errors.New("forbidden file format")
	default:
		return "file", nil
	}
}

func isValidMIM(buff []byte, ext string) bool {
	// kind, _ := filetype.Match(buff)

	m := mimetype.Detect(buff)
	if m == nil {
		return false
	}

	if isBinary(m.Extension()) {
		return false
	}

	return true

}

func isBinary(ext string) bool {
	exist := false
	for _, frmt := range uploader.UploadFileFormat {
		if ext == frmt {
			exist = true
		}
	}

	return !exist
}

func checkDuplicateFile(ctx context.Context, filename string) (fi *File, isDupFile bool) {
	dupfi := new(File)
	if err := dupfi.loadByName(ctx, filename); err != nil {
		return nil, false
	}

	if dupfi.IsDeleted {
		dupfi.IsDeleted = false
		dupfi.save(ctx)
	}

	diskPath := filepath.Join(uploader.UploadPath, dupfi.Path)
	if _, err := os.Stat(diskPath); !os.IsNotExist(err) {
		return dupfi, true
	}

	return nil, false
}

func mkDiskDirAll(relativeDirPath string) {
	diskDirPath := filepath.Join(uploader.UploadPath, relativeDirPath)
	if _, err := os.Stat(diskDirPath); os.IsNotExist(err) {
		os.MkdirAll(diskDirPath, 0777)
	}
}
