package extension

import (
	"bytes"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/consts"
	freeswitchdomain "company/ipcc/contactCenter/internal/domain/freeswitchDomain"
	"company/ipcc/contactCenter/internal/domain/recording"
	"context"
	"path"
	"time"

	"mime/multipart"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/tealeg/xlsx"
)

// Extension is a struct that represents an extension
type Extension struct {
	UUID                    string `gorm:"column:extension_uuid;primaryKey"`
	Extension               string
	Password                string
	AccountCode             string `gorm:"column:accountcode"`
	EffectiveCallerIDName   string
	EffectiveCallerIDNumber string
	OutboundCallerIDName    string
	OutboundCallerIDNumber  string
	EmergencyCallerIDName   string
	EmergencyCallerIDNumber string
	DirectoryVisible        string
	DirectoryExtenVisible   string
	LimitMax                string
	LimitDestination        string
	CallTimeout             string
	UserRecord              string
	HoldMusic               string
	ExtensionType           string
	DomainUUID              string
	UserContext             string
	Enabled                 string
	Description             string
	HoldMusicObj            recording.Recording `gorm:"-"`
	InsertDate              time.Time
}

// Extensions is a slice of Extension
type Extensions []Extension

// Upsert is a method that inserts or updates an extension
func (e *Extension) Upsert(ctx context.Context) error {
	var err error
	conf := config.Get().CallCenter
	e.AccountCode = conf.Host
	e.EffectiveCallerIDName = e.Extension
	e.EffectiveCallerIDNumber = e.Extension
	e.OutboundCallerIDName = e.Extension
	e.OutboundCallerIDNumber = e.Extension
	e.EmergencyCallerIDName = e.Extension
	e.EmergencyCallerIDNumber = e.Extension
	e.DirectoryVisible = "true"
	e.DirectoryExtenVisible = "true"
	e.LimitMax = "10"
	e.LimitDestination = "!USER_BUSY"
	e.UserRecord = "all"
	e.ExtensionType = "default"
	e.DomainUUID, err = freeswitchdomain.DomainUUID(ctx)
	if err != nil {
		return errors.NewByError(err)
	}
	e.UserContext = conf.Host
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.ExtensionTable)
	if e.isDuplicate(ctx) {
		return errors.New(errors.ExtensionDuplicate)
	}
	if e.UUID != "" {
		return dbConn.Omit("insert_date").Save(e).Error
	}

	e.UUID = uuid.New().String()
	e.InsertDate = time.Now()
	if err := dbConn.Where("extension = ? ", e.Extension).Create(e).Error; err != nil {
		return errors.NewByError(err)
	}
	return nil

}

// List is a method that lists extensions
func (es *Extensions) List(ctx context.Context, p *web.Pagination, extension string) error {
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.ExtensionTable)
	if extension != "" {
		dbConn = dbConn.Where("extension ILIKE ?", "%"+extension+"%")
	}
	if p != nil {
		if err := dbConn.Count(&p.TotalCount).Error; err != nil {
			return errors.NewByError(err)
		}
		dbConn = dbConn.Offset(p.Offset).Limit(p.Limit)

	}

	if err := dbConn.Order("insert_date desc").Find(es).Error; err != nil {
		return errors.NewByError(err)
	}
	return nil
}

// LoadByExtensionOrUUID is a method that loads an extension by extension or uuid
func (e *Extension) LoadByExtensionOrUUID(ctx context.Context) error {
	if e.UUID == "" && e.Extension == "" {
		return errors.New(errors.MissingExtensionOrUUID)
	}
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.ExtensionTable)
	if e.UUID != "" {
		dbConn = dbConn.Where("extension_uuid =  ?", e.UUID)
	}
	if e.Extension != "" {
		dbConn = dbConn.Where("extension = ?", e.Extension)
	}

	err := dbConn.First(e).Error
	if err != nil {
		return errors.NewByError(err)
	}

	recs := new(recording.Recordings)
	if err := recs.LoadByFileName(ctx, []string{path.Base(e.HoldMusic)}); err != nil {
		return errors.NewByError(err)
	}

	for _, rec := range *recs {
		if rec.RecordingFilename == path.Base(e.HoldMusic) {
			e.HoldMusicObj = rec
		}

	}

	return nil
}

// Delete is a method that deletes an extension
func (e *Extension) Delete(ctx context.Context) error {
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.ExtensionTable)
	if e.UUID != "" {
		if err := dbConn.Where("extension_uuid =  ?", e.UUID).Delete(e).Error; err != nil {
			return errors.NewByError(err)
		}
		return nil
	}

	return dbConn.Where("extension = ?", e.Extension).Delete(e).Error
}

// ToggleStatus is a method that toggles the status of an extension
func (e *Extension) ToggleStatus(ctx context.Context) error {
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.ExtensionTable)
	if err := e.LoadByExtensionOrUUID(ctx); err != nil {
		return err
	}

	enabled, err := strconv.ParseBool(e.Enabled)
	if err != nil {
		return err
	}
	removeCacheFile(ctx, e.Extension)

	return dbConn.Where("extension_uuid =  ?", e.UUID).Update("enabled", strconv.FormatBool(!enabled)).Error

}

// InsertMany is a method that inserts  many extensions by excel file
func InsertMany(ctx context.Context, file *multipart.FileHeader) (*bytes.Buffer, bool, error) {
	es := new(Extensions)
	if err := es.readExcelFile(file); err != nil {
		return nil, false, err
	}

	if len(*es) == 0 {
		return nil, false, errors.New(errors.NoDataFound)
	}

	hasError := false

	excel := xlsx.NewFile()
	sheet, _ := excel.AddSheet("Sheet1")
	row := sheet.AddRow()
	row.AddCell().SetString("extension")
	row.AddCell().SetString("error")
	for _, e := range *es {
		if err := e.Upsert(ctx); err != nil {
			hasError = true
			row = sheet.AddRow()
			row.AddCell().SetString(e.Extension)
			row.AddCell().SetString(err.Error())
		}
	}

	if hasError {
		buf := new(bytes.Buffer)
		if err := excel.Write(buf); err != nil {
			return nil, false, errors.NewByError(err)
		}
		return buf, true, nil
	}

	return nil, false, nil
}

func (es *Extensions) readExcelFile(file *multipart.FileHeader) error {
	f, err := file.Open()
	if err != nil {
		return errors.NewByError(err)
	}
	defer f.Close()

	xlFile, err := xlsx.OpenReaderAt(f, file.Size)
	if err != nil {
		return errors.NewByError(err)
	}

	for _, sh := range xlFile.Sheets {
		for i, r := range sh.Rows {
			e := Extension{}
			if i == 0 {
				continue
			}
			if len(r.Cells) < 6 {
				continue
			}
			e.Extension = r.Cells[0].String()
			e.Password = r.Cells[1].String()
			e.CallTimeout = r.Cells[2].String()

			e.HoldMusic = r.Cells[3].String()
			e.Enabled = strings.ToLower(r.Cells[5].String())
			e.Description = r.Cells[4].String()
			(*es) = append((*es), e)
		}
	}

	return nil
}

func (e *Extension) isDuplicate(ctx context.Context) bool {
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.ExtensionTable)

	dbConn = dbConn.Where("extension = ?", e.Extension)

	if e.UUID != "" {
		dbConn = dbConn.Where("extension_uuid != ?", e.UUID)
	}

	var count int64
	err := dbConn.Count(&count).Error
	if err != nil || count > 0 {
		return true
	}

	return false
}
