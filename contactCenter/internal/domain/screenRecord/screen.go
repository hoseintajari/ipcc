package screenRecord

import (
	"bytes"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/jwt"
	"company/ipcc/aecbase/log"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/consts"
	"context"
	"crypto/md5"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

// CDR :
type CDR struct {
	UUID            string
	ScreenRecording string
}

// Save saves the screen recording.
func Save(ctx context.Context, f *multipart.FileHeader, direction, number string) error {

	token := ctx.Value("user-token")
	userToken, ok := token.(*jwt.UserToken)
	if !ok {
		return errors.New(errors.Unauthorized)
	}
	extensionNumber := userToken.Properties["extensionNumber"]
	path, err := upload(f)
	if err != nil {
		return err
	}

	bkgContext := log.CopyContextVal(context.Background(), ctx)

	newCtx, cancel := context.WithTimeout(bkgContext, time.Minute*3)
	go func(newctx context.Context, cancel context.CancelFunc) {
		dbConn := db.GetSQLDB(newctx, config.Get().FreeSwitchDB.DBName).Table(consts.CDRTableName)
		defer cancel()
		cdr, err := findLastCDR(newctx, extensionNumber, direction, number)
		if err != nil {
			newctx = log.SetResponseBodyToLoggerContext(newctx, "error in find cdr for upload ")
			log.Error(newctx, err.Error())
			return
		}

		if cdr == nil {
			log.Info(newctx, "find cdr for upload screen record is empty ")
			return
		}

		newctx = log.SetRequestBodyToLoggerContext(newctx, cdr)

		newctx = log.SetResponseBodyToLoggerContext(newctx, cdr)
		log.Info(newctx, "find cdr for upload screen record")

		err = dbConn.Table(consts.CDRTableName).Where("uuid = ? ", cdr.UUID).
			Update("screen_recording", path).Error
		if err != nil {
			newctx = log.SetResponseBodyToLoggerContext(newctx, "error update cdr table for upload screen record ")
			log.Error(newctx, err.Error())
			return
		}
	}(newCtx, cancel)

	return nil

}

func findLastCDR(ctx context.Context, extensionNumber, direction, number string) (*CDR, error) {

	ticker := time.NewTicker(5 * time.Second)
	now := time.Now()
	cdr := new(CDR)
	var err error
	for range ticker.C {
		if time.Since(now) > time.Minute*2 {
			break
		}
		cdr, err = findCDR(ctx, extensionNumber, direction, number)
		if err != nil {
			continue
		}
		//before has screen record
		if cdr.ScreenRecording != "" {
			continue
		}
		//else (find cdr)
		break

	}

	if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if cdr.ScreenRecording != "" {
		ctx = log.SetResponseBodyToLoggerContext(ctx, cdr)
		log.Info(ctx, "find cdr for upload screen record is empty ")
		return nil, nil
	}

	return cdr, nil
}

// GetByName retrieves the screen recording file by name.
func GetByName(fileName string) (*bytes.Buffer, error) {
	// Construct file path
	filePath := filepath.Join(config.Get().ScreenRecordFolder, fileName)

	// Check if file exists
	_, err := os.Stat(filePath)
	if err != nil {
		return nil, errors.NewByError(err)
	}

	f, err := os.Open(filePath)

	if err != nil {
		return nil, errors.NewByError(err)
	}

	buff := new(bytes.Buffer)

	if _, err := io.Copy(buff, f); err != nil {
		return nil, errors.NewByError(err)
	}

	return buff, nil
}

// upload uploads the screen recording file.
func upload(f *multipart.FileHeader) (string, error) {
	// Get save directory
	savePath, err := checkSavePath()
	if err != nil {
		return "", err
	}

	src, err := f.Open()
	if err != nil {
		return "", errors.NewByError(err)
	}

	contentType := f.Header.Get("Content-Type")

	filename := fileName(src, f.Filename, contentType)

	// Create destination file path
	filePath := filepath.Join(config.Get().ScreenRecordFolder, savePath, filename)

	dst, err := os.Create(filePath)
	if err != nil {
		return "", errors.NewByError(err)
	}

	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return "", errors.NewByError(err)
	}

	return filepath.Join(savePath, filename), nil
}

// findCDR find last cdr
func findCDR(ctx context.Context, userExtension, direction, number string) (*CDR, error) {
	dbConn := db.GetSQLDB(ctx, config.Get().FreeSwitchDB.DBName).Table(consts.CDRTableName)
	sc := new(CDR)
	db := dbConn
	// Where("direction = ? ", direction).
	// Where("hangup_cause = ? ", "NORMAL_CLEARING")

	if direction == "inbound" {
		db = db.Where("caller_id_number= ?  AND bridge_channel ILIKE ?", number, "%"+userExtension+"%")

	} else {
		db = db.Where("destination_number = ? AND caller_id_number = ? ", number, userExtension)
	}
	err := db.Order("start_stamp DESC").
		Limit(1).
		Select("screen_recording,uuid").
		First(sc).Error
	if err != nil {
		return nil, errors.NewByError(err)
	}
	return sc, nil
}

// checkSavePath checks and creates the directory for saving screen recordings.
func checkSavePath() (string, error) {

	now := time.Now()
	dir := now.Format("2006/01/02")

	// Check if directory exists, create if not
	_, err := os.Stat(config.Get().ScreenRecordFolder + "/" + dir)
	if os.IsNotExist(err) {
		err = os.MkdirAll(config.Get().ScreenRecordFolder+"/"+dir, 0755)
		if err != nil {
			return "", errors.NewByError(err)
		}
	}
	if err != nil {
		return "", errors.NewByError(err)

	}
	return dir, nil
}

func md5sum(src io.ReadSeeker) string {
	defer src.Seek(0, 0) // to be on safe side.
	hsh := md5.New()
	if _, err := io.Copy(hsh, src); err != nil {
		return strconv.Itoa(int(time.Now().UnixNano()))
	}
	return fmt.Sprintf("%x", hsh.Sum(nil))
}

func fileName(src multipart.File, fileName, contentType string) string {
	if filepath.Ext(fileName) != "" {
		return md5sum(src) + filepath.Ext(fileName)
	}

	ext := getFileExtensionFromContentType(contentType)

	return md5sum(src) + "." + ext
}

func getFileExtensionFromContentType(contentType string) string {
	parts := strings.Split(contentType, "/")

	extension := parts[len(parts)-1]
	extension = strings.Split(extension, ";")[0]

	return extension
}
