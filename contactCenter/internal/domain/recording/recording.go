package recording

import (
	"bytes"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/log"
	"company/ipcc/aecbase/rest"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/consts"
	freeswitchdomain "company/ipcc/contactCenter/internal/domain/freeswitchDomain"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"time"

	"github.com/google/uuid"
)

// Recording :
type Recording struct {
	UUID                 string `gorm:"column:recording_uuid;primaryKey"`
	DomainUUID           string
	RecordingFilename    string
	RecordingName        string
	RecordingDescription string
	FullPath             string `gorm:"-"`
	PlayVoicePath        string `gorm:"-"`
	InsertDate           time.Time
}

// Recordings :
type Recordings []Recording

// Upsert :
func (r *Recording) Upsert(ctx context.Context, file *multipart.FileHeader) error {
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.RecordingTable)
	if r.UUID != "" {
		if err := dbConn.Where("recording_uuid = ?", r.UUID).UpdateColumn("recording_name", r.RecordingName).UpdateColumn("recording_description", r.RecordingDescription).Error; err != nil {
			return errors.NewByError(err)
		}
		return nil
	}
	err := uploadFile(ctx, file)
	if err != nil {
		return err
	}
	r.InsertDate = time.Now()
	r.RecordingFilename = file.Filename
	r.DomainUUID, err = freeswitchdomain.DomainUUID(ctx)
	if err != nil {
		return err
	}
	r.UUID = uuid.New().String()
	if err := dbConn.Create(r).Error; err != nil {
		return errors.NewByError(err)
	}
	return nil

}

// List  return list by pagination
func (rs *Recordings) List(ctx context.Context, p *web.Pagination, name string) error {
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.RecordingTable)
	if name != "" {
		dbConn = dbConn.Where("recording_name ilike ?", "%"+name+"%")
	}
	if err := dbConn.Count(&p.TotalCount).Error; err != nil {
		return errors.NewByError(err)
	}

	err := dbConn.Order("insert_date desc").Limit(p.Limit).Offset(p.Offset).Find(rs).Error
	if err != nil {
		return errors.NewByError(err)
	}

	for i := range *rs {
		(*rs)[i].FullPath = config.Get().CallCenter.RecordingPath + "/" + config.Get().CallCenter.Context + "/" + (*rs)[i].RecordingFilename
		(*rs)[i].PlayVoicePath = (*rs)[i].RecordingFilename
	}
	return nil

}

// Load : load by uuid
func (r *Recording) Load(ctx context.Context) error {
	err := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.RecordingTable).Where("recording_uuid = ?", r.UUID).First(r).Error
	if err != nil {
		return errors.NewByError(err)
	}

	r.FullPath = config.Get().CallCenter.RecordingPath + r.RecordingFilename
	r.PlayVoicePath = r.RecordingFilename
	return nil
}

// Delete : delete by uuid
func (r *Recording) Delete(ctx context.Context) error {
	if err := r.Load(ctx); err != nil {
		return errors.NewByError(err)
	}
	if err := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.RecordingTable).Where("recording_uuid = ?", r.UUID).Delete(r).Error; err != nil {
		return errors.NewByError(err)
	}

	r.removeFileFromFreeswitch(ctx)
	return nil
}

func (r *Recording) removeFileFromFreeswitch(ctx context.Context) {
	conf := config.Get().CallCenter
	req := new(rest.Request)
	req.SetMethod(http.MethodDelete)
	req.SetContext(ctx)
	uRl := conf.VoiceURL + "/remove/voice?name=" + url.QueryEscape(r.PlayVoicePath)
	req.SetURL(uRl)
	req.SetHeader("Token", conf.VoiceToken)
	ctx = log.SetRequestBodyToLoggerContext(ctx, uRl)
	ctx = log.SetStartTimeToLoggerContext(ctx, time.Now())
	resp, err := req.Send()
	if err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error remove file from voice server")
		return
	}

	if resp.StatusCode == http.StatusOK {
		return
	}

	var response struct {
		Error string `json:"error"`
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error read response of remove file from voice server")
		return
	}
	defer resp.Body.Close()
	if err := json.Unmarshal(b, &response); err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, string(b))
		log.Error(ctx, "error unmarshal response remove file from voice server : "+err.Error())
		return
	}

	ctx = log.SetResponseBodyToLoggerContext(ctx, string(b))
	log.Error(ctx, "error remove file from voice server")

}

func uploadFile(ctx context.Context, file *multipart.FileHeader) error {
	conf := config.Get().CallCenter
	req := new(rest.Request)
	req.SetMethod(http.MethodPost)
	req.SetContext(ctx)
	req.SetURL(conf.VoiceURL + "/upload/voice")
	req.SetHeader("Token", conf.VoiceToken)
	payload := &bytes.Buffer{}
	writer := multipart.NewWriter(payload)
	f, err := file.Open()
	if err != nil {
		return errors.NewByError(err)
	}

	byt, err := io.ReadAll(f)
	if err != nil {
		return errors.NewByError(err)
	}

	part1, err := writer.CreateFormFile("file", file.Filename)
	if err != nil {
		return errors.NewByError(err)
	}

	_, err = io.Copy(part1, bytes.NewBuffer(byt))
	if err != nil {
		return errors.NewByError(err)
	}
	err = writer.Close()
	if err != nil {
		return nil
	}
	req.SetBody(payload)
	req.SetHeader("Content-Type", writer.FormDataContentType())
	ctx = log.SetStartTimeToLoggerContext(ctx, time.Now())
	resp, err := req.Send()
	if err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error upload file to voice server")
		return errors.NewByError(err)
	}

	if resp.StatusCode == http.StatusOK {
		return nil
	}

	var response struct {
		Error string `json:"error"`
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error read response upload file to voice server")
		return errors.NewByError(err)
	}
	defer resp.Body.Close()
	if err := json.Unmarshal(b, &response); err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, string(b))
		log.Error(ctx, "error unmarshal response upload file to voice server : "+err.Error())
		return errors.NewByError(err)
	}

	ctx = log.SetResponseBodyToLoggerContext(ctx, string(b))
	log.Error(ctx, "error upload file to voice server")

	return errors.New(response.Error)
}

// LoadByFileName load by file name
func (rs *Recordings) LoadByFileName(ctx context.Context, names []string) error {
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.RecordingTable)
	if err := dbConn.Where("recording_filename in (?)", names).Find(rs).Error; err != nil {
		return errors.NewByError(err)
	}

	for i := range *rs {
		(*rs)[i].FullPath = config.Get().CallCenter.RecordingPath + "/" + config.Get().CallCenter.Context + "/" + (*rs)[i].RecordingFilename
		(*rs)[i].PlayVoicePath = (*rs)[i].RecordingFilename
	}

	return nil
}
