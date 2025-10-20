package queue

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/log"
	"company/ipcc/aecbase/rest"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/consts"
	freeswitchdomain "company/ipcc/contactCenter/internal/domain/freeswitchDomain"
	"company/ipcc/contactCenter/internal/domain/recording"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"path"
	"time"

	"github.com/google/uuid"
)

// IVRMenu is a struct that represents a IVRMenu
type IVRMenu struct {
	ID                        string `gorm:"column:ivr_menu_uuid;primaryKey"`
	DomainUUID                string `gorm:"column:domain_uuid"`
	DialplanUUID              string
	IVRMenuName               string
	IVRMenuExtension          string
	IVRMenuLanguage           string
	IVRMenuDialect            string
	IVRMenuVoice              string
	IVRMenuGreetLong          string
	IVRMenuGreetLongObject    recording.Recording `gorm:"-"`
	IVRMenuGreetShort         string
	IVRMenuGreetShortObject   recording.Recording `gorm:"-"`
	IVRMenuInvalidSound       string
	IVRMenuInvalidSoundObject recording.Recording `gorm:"-"`
	IVRMenuTTSEngine          string
	IVRMenuTTSVoice           string
	IVRMenuConfirmAttempts    int
	IVRMenuTimeout            int
	IVRMenuExitAPP            string
	IVRMenuInterDigitTimeout  int
	IVRMenuMaxFailures        int
	IVRMenuMaxTimeouts        int
	IVRMenuDigitLen           int
	IVRMenuDirectDial         string
	IVRMenuRingback           string
	IVRMenuContext            string
	IVRMenuEnabled            string
	IVRMenuDescription        string
	IVRMenuOptions            []IVRMenuOption `gorm:"foreignKey:ivr_menu_uuid;references:ID"`
	InsertDate                time.Time
}

// IVRMenus is a list of IVRMenu
type IVRMenus []IVRMenu

// Upsert :
func (ivr *IVRMenu) Upsert(ctx context.Context) error {
	var err error
	uuidStr := ivr.ID
	if uuidStr == "" {
		uuidStr = uuid.NewString()
	}
	if isDuplicateIVR(ctx, ivr.ID, ivr.IVRMenuExtension) {
		return errors.New(errors.IVRExtensionDuplicate)
	}
	ivr.DomainUUID, err = freeswitchdomain.DomainUUID(ctx)
	if err != nil {
		return err
	}
	// ivr.IVRMenuExitAPP = "hangup"
	ivr.IVRMenuLanguage = "en"
	ivr.IVRMenuDialect = "us"
	ivr.IVRMenuVoice = "callie"
	ivr.IVRMenuTTSEngine = "flite"
	ivr.IVRMenuTTSVoice = "rms"
	ivr.IVRMenuConfirmAttempts = 1
	ivr.IVRMenuInterDigitTimeout = 50000
	ivr.IVRMenuMaxFailures = 3000
	ivr.IVRMenuMaxTimeouts = 2000
	ivr.IVRMenuTimeout = ivr.IVRMenuTimeout * 1000
	ivr.IVRMenuDigitLen = 1
	ivr.IVRMenuDirectDial = "false"
	ivr.IVRMenuContext = config.Get().CallCenter.Context
	ivr.IVRMenuEnabled = "true"
	ivr.IVRMenuRingback = "local_stream://default"
	d := new(DialPlan)
	d.DialplanName = ivr.IVRMenuName
	d.DialplanNumber = ivr.IVRMenuExtension
	d.ID = uuid.NewString()
	d.DialplanXML = ivr.generateXML(uuidStr, d.ID)
	d.AppUUID = config.Get().CallCenter.AppUUID
	d.DialplanContext = config.Get().CallCenter.Context
	d.DialplanEnabled = "true"
	d.DialplanOrder = 230
	d.DialplanContinue = "false"
	d.DomainUUID = ivr.DomainUUID
	ivr.DialplanUUID = d.ID
	ivr.IVRMenuGreetLong = path.Base(ivr.IVRMenuGreetLong)
	ivr.IVRMenuGreetShort = path.Base(ivr.IVRMenuGreetShort)
	ivr.IVRMenuInvalidSound = path.Base(ivr.IVRMenuInvalidSound)
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.IVRMenu)

	if ivr.ID != "" {
		if err := dbConn.Where("ivr_menu_uuid = ?", ivr.ID).Omit("IVRMenuOptions", "InsertDate").Save(ivr).Error; err != nil {
			return errors.NewByError(err)
		}
	} else {
		ivr.ID = uuidStr
		ivr.InsertDate = time.Now()
		if err := dbConn.Omit("IVRMenuOptions").Create(ivr).Error; err != nil {
			return errors.NewByError(err)
		}
	}

	if err := d.Upsert(ctx); err != nil {
		return err
	}

	if err := ivr.UpsertOption(ctx); err != nil {
		return (err)
	}

	conf := config.Get().CallCenter
	cacheFile := conf.CacheFilePath + "dialplan." + conf.Context
	removeCacheFile(ctx, cacheFile)

	return nil
}

func isDuplicateIVR(ctx context.Context, uuid, extensionNumber string) bool {
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.IVRMenu)

	if uuid != "" {
		dbConn = dbConn.Where("ivr_menu_uuid != ?", uuid)
	}

	var count int64
	err := dbConn.Where("ivr_menu_extension = ?", extensionNumber).Count(&count).Error

	if err != nil || count > 0 {
		return true
	}
	return false
}

// Load  load by extension or id
func (ivr *IVRMenu) Load(ctx context.Context) error {
	if ivr.ID == "" {
		return errors.New(errors.IdRequired)
	}
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.IVRMenu)
	if ivr.ID != "" {
		dbConn = dbConn.Where("ivr_menu_uuid = ?", ivr.ID)
	}

	err := dbConn.Preload("IVRMenuOptions").First(ivr).Error

	if err != nil {
		return errors.NewByError(err)
	}

	recs := new(recording.Recordings)

	if err := recs.LoadByFileName(ctx, []string{ivr.IVRMenuGreetLong, ivr.IVRMenuGreetShort, ivr.IVRMenuInvalidSound}); err != nil {
		return errors.NewByError(err)
	}

	for _, rec := range *recs {

		if rec.RecordingFilename == ivr.IVRMenuGreetLong {
			ivr.IVRMenuGreetLongObject = rec
			ivr.IVRMenuGreetLong = rec.FullPath
		}
		if rec.RecordingFilename == ivr.IVRMenuGreetShort {
			ivr.IVRMenuGreetShortObject = rec
			ivr.IVRMenuGreetShort = rec.FullPath
		}
		if rec.RecordingFilename == ivr.IVRMenuInvalidSound {
			ivr.IVRMenuInvalidSoundObject = rec
			ivr.IVRMenuInvalidSound = rec.FullPath
		}

	}

	ivr.IVRMenuTimeout = ivr.IVRMenuTimeout / 1000

	return nil
}

// List : list ivrs
func (ivrs *IVRMenus) List(ctx context.Context, p *web.Pagination, search string) error {

	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.IVRMenu)
	if search != "" {
		dbConn = dbConn.Where("ivr_menu_name ILIKE ? OR ivr_menu_extension LIKE ? ", "%"+search+"%", "%"+search+"%")
	}

	if p != nil {
		if err := dbConn.Count(&p.TotalCount).Error; err != nil {
			return errors.NewByError(err)
		}
		dbConn = dbConn.Offset(p.Offset).Limit(p.Limit)
	}

	if err := dbConn.Preload("IVRMenuOptions").Order("insert_date desc").Find(ivrs).Error; err != nil {
		return errors.NewByError(err)
	}

	names := []string{}

	for _, ivr := range *ivrs {
		names = append(names, ivr.IVRMenuGreetLong, ivr.IVRMenuGreetShort, ivr.IVRMenuInvalidSound)
	}

	recs := new(recording.Recordings)

	if err := recs.LoadByFileName(ctx, names); err != nil {
		return errors.NewByError(err)
	}

	for i, ivr := range *ivrs {
		for _, rec := range *recs {

			if rec.RecordingFilename == ivr.IVRMenuGreetLong {
				(*ivrs)[i].IVRMenuGreetLongObject = rec
				(*ivrs)[i].IVRMenuGreetLong = rec.FullPath
			}
			if rec.RecordingFilename == ivr.IVRMenuGreetShort {
				(*ivrs)[i].IVRMenuGreetShortObject = rec
				(*ivrs)[i].IVRMenuGreetShort = rec.FullPath
			}
			if rec.RecordingFilename == ivr.IVRMenuInvalidSound {
				(*ivrs)[i].IVRMenuInvalidSoundObject = rec
				(*ivrs)[i].IVRMenuInvalidSound = rec.FullPath
			}
		}
		(*ivrs)[i].IVRMenuTimeout = (*ivrs)[i].IVRMenuTimeout / 1000

	}

	return nil
}

// RemoveIVR removes a ivr
func RemoveIVR(ctx context.Context, uuid string) error {
	ivr := new(IVRMenu)
	ivr.ID = uuid
	if err := ivr.Load(ctx); err != nil {
		return (err)
	}
	if err := ivr.removeAllOptions(ctx); err != nil {
		return (err)
	}

	if err := ivr.removeDialPlan(ctx); err != nil {
		return (err)
	}

	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.IVRMenu)
	if err := dbConn.Where("ivr_menu_uuid = ?", ivr.ID).Delete(&IVRMenu{}).Error; err != nil {
		return errors.NewByError(err)
	}

	conf := config.Get().CallCenter
	cacheFile := conf.CacheFilePath + "dialplan." + conf.Context
	removeCacheFile(ctx, cacheFile)

	return nil
}

func removeCacheFile(ctx context.Context, fileName string) {
	conf := config.Get().CallCenter
	req := new(rest.Request)
	req.SetMethod(http.MethodGet)
	req.SetContext(ctx)
	req.SetURL(conf.VoiceURL + "/remove/dialplan?filename=" + url.QueryEscape(fileName))
	req.SetHeader("Token", conf.VoiceToken)
	ctx = log.SetStartTimeToLoggerContext(ctx, time.Now())
	resp, err := req.Send()
	if err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		log.Error(ctx, "error remove cache file")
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
		log.Error(ctx, "error read response remove cache file server")
		return
	}
	defer resp.Body.Close()
	if err := json.Unmarshal(b, &response); err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, string(b))
		log.Error(ctx, "error unmarshal response cache file voice server : "+err.Error())
		return
	}

	ctx = log.SetResponseBodyToLoggerContext(ctx, string(b))
	log.Error(ctx, "error remove cache voice server")

	return

}
