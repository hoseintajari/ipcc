package queue

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/jwt"
	"company/ipcc/aecbase/translate"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/agent"
	"company/ipcc/contactCenter/internal/domain/command"
	"company/ipcc/contactCenter/internal/domain/consts"
	freeswitchdomain "company/ipcc/contactCenter/internal/domain/freeswitchDomain"
	"company/ipcc/contactCenter/internal/domain/recording"
	"context"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Queue is a struct that represents a queue
type Queue struct {
	ID                                     string `gorm:"column:call_center_queue_uuid;primaryKey"`
	DomainUUID                             string `gorm:"column:domain_uuid"`
	DialplanUUID                           string
	QueueName                              string
	QueueExtension                         string
	QueueStrategy                          string
	QueueGreeting                          string
	QueueGreetingObject                    recording.Recording `gorm:"-"`
	QueueMohSound                          string
	QueueMohSoundObject                    recording.Recording `gorm:"-"`
	QueueRecordTemplate                    string
	QueueTimeBaseScore                     string
	QueueTimeBaseScoreSec                  int
	QueueMaxWaitTime                       int
	QueueMaxWaitTimeWithNoAgent            int
	QueueMaxWaitTimeWithNoAgentTimeReached int
	QueueTierRulesApply                    string
	QueueTierRuleWaitSecond                int
	QueueTierRuleNoAgentNoWait             string
	QueueDiscardAbandonedAfter             int
	QueueTierRuleWaitMultiplyLevel         string
	QueueCCExitKeys                        string
	QueueContext                           string
	QueueExtraConfig                       *string
	QueueCidPrefix                         *string
	QueueAbandonedResumeAllowed            string
	Tier                                   []Tier `gorm:"foreignKey:call_center_queue_uuid;references:ID"`
	InsertDate                             time.Time
	State                                  string `gorm:"-"`
	OutboundNumber                         string
}

// Queues is a list of queues
type Queues []Queue

// StrategyList returns a list of strategies
func StrategyList(ctx context.Context) []map[string]string {
	ringAll := "ring-all"
	longestIdleAgent := "longest-idle-agent"
	roundRobin := "round-robin"
	topDown := "top-down"
	agentWithLeastTalkTime := "agent-with-least-talk-time"
	agentWithFewestCalls := "agent-with-fewest-calls"
	sequentiallyByAgentOrder := "sequentially-by-agent-order"
	random := "random"

	return []map[string]string{
		{"id": ringAll, "name": translate.Translate(ctx, ringAll)},
		{"id": longestIdleAgent, "name": translate.Translate(ctx, longestIdleAgent)},
		{"id": roundRobin, "name": translate.Translate(ctx, roundRobin)},
		{"id": topDown, "name": translate.Translate(ctx, topDown)},
		{"id": agentWithLeastTalkTime, "name": translate.Translate(ctx, agentWithLeastTalkTime)},
		{"id": agentWithFewestCalls, "name": translate.Translate(ctx, agentWithFewestCalls)},
		{"id": sequentiallyByAgentOrder, "name": translate.Translate(ctx, sequentiallyByAgentOrder)},
		{"id": random, "name": translate.Translate(ctx, random)},
	}

}

// Upsert : inserts or updates a queue
func (q *Queue) Upsert(ctx context.Context) error {
	uuidStr := q.ID
	if uuidStr == "" {
		uuidStr = uuid.NewString()
	}
	q.QueueAbandonedResumeAllowed = "false"

	if isDuplicateQueue(ctx, q.ID, q.QueueExtension) {
		return errors.New(errors.QueueExtensionDuplicate)
	}

	tmp := new(Queue)
	if q.ID != "" {
		tmp.ID = q.ID
		if err := tmp.Load(ctx); err != nil {
			return err
		}
	}

	newTiers, removetiers := tmp.newTiers(q)

	q.QueueContext = config.Get().CallCenter.Context
	q.QueueDiscardAbandonedAfter = 90
	q.QueueMaxWaitTimeWithNoAgentTimeReached = 100
	q.QueueRecordTemplate = q.template()
	q.QueueTierRuleNoAgentNoWait = "true"
	q.QueueTierRuleWaitMultiplyLevel = "true"
	q.QueueTierRuleWaitSecond = 100
	q.QueueTierRulesApply = "false"
	q.QueueTimeBaseScore = "system"

	d := new(DialPlan)
	d.DialplanName = q.QueueName
	d.DialplanNumber = q.QueueExtension
	d.ID = uuid.NewString()

	d.DialplanXML = q.generateXML(uuidStr, d.ID)
	if q.QueueGreeting != "" {
		q.QueueGreeting = path.Base(q.QueueGreeting)
	}
	var err error
	q.DomainUUID, err = freeswitchdomain.DomainUUID(ctx)
	if err != nil {
		return err
	}

	q.DialplanUUID = d.ID
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.QueueTableName)
	if q.ID != "" {
		err := dbConn.Where("call_center_queue_uuid = ?", q.ID).Omit("Tier").Save(q).Error
		if err != nil {
			return errors.NewByError(err)
		}
	} else {
		q.ID = uuidStr
		q.InsertDate = time.Now()
		err = dbConn.Omit("Tier").Create(q).Error
		if err != nil {
			return errors.NewByError(err)
		}
	}

	if err := d.Upsert(ctx); err != nil {
		return err
	}

	conf := config.Get().CallCenter
	cacheFile := conf.CacheFilePath + "dialplan." + conf.Context
	removeCacheFile(ctx, cacheFile)

	cacheFile = conf.CacheFilePath + "configuration.callcenter.conf.call-center-app"
	removeCacheFile(ctx, cacheFile)

	// cmd := "reloadxml"
	// args := ""
	// if err := command.RunCommand(ctx, cmd, args); err != nil {
	// 	return err
	// }

	cmd := "callcenter_config queue reload "
	args := q.QueueExtension + "@" + config.Get().CallCenter.Context
	if err := command.RunCommand(ctx, cmd, args); err != nil {
		return err
	}

	if err := q.UpsertTier(ctx, newTiers, removetiers); err != nil {
		return err
	}

	return nil
}

func (q *Queue) template() string {
	return fmt.Sprintf(config.Get().CallCenter.RecordingPath+"/%s/archive/${strftime(%%Y)}/${strftime(%%b)}/${strftime(%%d)}/${uuid}.${record_ext}", config.Get().CallCenter.Context)
}

// Load  load by extension or id
func (q *Queue) Load(ctx context.Context) error {
	if q.ID == "" {
		return errors.NewErrorf("id is required")
	}
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.QueueTableName)
	if q.ID != "" {
		dbConn = dbConn.Where("call_center_queue_uuid = ?", q.ID)
	}

	err := dbConn.Preload("Tier").First(q).Error

	if err != nil {
		return errors.NewByError(err)
	}

	recs := new(recording.Recordings)

	if err := recs.LoadByFileName(ctx, []string{path.Base(q.QueueMohSound), q.QueueGreeting}); err != nil {
		return errors.NewByError(err)
	}

	for _, rec := range *recs {
		if rec.RecordingFilename == path.Base(q.QueueMohSound) {
			q.QueueMohSoundObject = rec
			q.QueueMohSound = rec.FullPath
		}
		if rec.RecordingFilename == q.QueueGreeting {
			q.QueueGreetingObject = rec
			q.QueueGreeting = rec.FullPath
		}

	}

	return nil
}

// List : list queues
func (qs *Queues) List(ctx context.Context, p *web.Pagination, search string) error {

	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.QueueTableName)
	if search != "" {
		dbConn = dbConn.Where("queue_name ILIKE ? OR queue_extension LIKE ? ", "%"+search+"%", "%"+search+"%")
	}

	if p != nil {
		if err := dbConn.Count(&p.TotalCount).Error; err != nil {
			return errors.NewByError(err)
		}
		dbConn = dbConn.Offset(p.Offset).Limit(p.Limit)
	}

	if err := dbConn.Preload("Tier").Order("insert_date desc").Find(qs).Error; err != nil {
		return errors.NewByError(err)
	}

	names := []string{}

	for _, q := range *qs {
		names = append(names, path.Base(q.QueueMohSound), q.QueueGreeting)
	}

	recs := new(recording.Recordings)

	if err := recs.LoadByFileName(ctx, names); err != nil {
		return errors.NewByError(err)
	}

	for i, q := range *qs {
		for _, rec := range *recs {
			if rec.RecordingFilename == path.Base(q.QueueMohSound) {
				(*qs)[i].QueueMohSoundObject = rec
				(*qs)[i].QueueMohSound = rec.FullPath

			}
			if rec.RecordingFilename == q.QueueGreeting {
				(*qs)[i].QueueGreetingObject = rec
				(*qs)[i].QueueGreeting = rec.FullPath
			}
		}
	}

	return nil
}

// ListBySelect list queues by select amd filter by extensions
func (qs *Queues) ListBySelect(ctx context.Context, extensions []string, selectStr string) error {
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.QueueTableName)
	if len(extensions) > 0 {
		dbConn = dbConn.Where("queue_extension in (?)", extensions)
	}

	if selectStr != "" {
		dbConn = dbConn.Select(selectStr)
	}

	if err := dbConn.Find(qs).Error; err != nil {
		return errors.NewByError(err)
	}

	return nil
}

// RemoveQueue removes a queue
func RemoveQueue(ctx context.Context, uuid string) error {
	q := new(Queue)
	q.ID = uuid
	if err := q.Load(ctx); err != nil {
		return err
	}
	if err := q.removeAllTiers(ctx); err != nil {
		return err
	}
	if err := q.removeTierFromFreeSwitch(ctx); err != nil {
		return err
	}

	if err := q.removeDialPlan(ctx); err != nil {
		return err
	}

	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.QueueTableName)
	if err := dbConn.Where("call_center_queue_uuid = ?", q.ID).Delete(&Queue{}).Error; err != nil {
		return errors.NewByError(err)
	}
	conf := config.Get().CallCenter
	cacheFile := conf.CacheFilePath + "dialplan." + conf.Context
	removeCacheFile(ctx, cacheFile)

	cacheFile = conf.CacheFilePath + "configuration.callcenter.conf.call-center-app"
	removeCacheFile(ctx, cacheFile)

	cmd := "callcenter_config queue unload "
	args := q.QueueExtension + "@" + config.Get().CallCenter.Context
	if err := command.RunCommand(ctx, cmd, args); err != nil {
		return err
	}
	return nil
}

func isDuplicateQueue(ctx context.Context, uuid, extensionNumber string) bool {
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.QueueTableName)

	if uuid != "" {
		dbConn = dbConn.Where("call_center_queue_uuid != ?", uuid)
	}

	var count int64
	err := dbConn.Where("queue_extension = ?", extensionNumber).Count(&count).Error

	if err != nil || count > 0 {
		return true
	}
	return false
}

// MyQueue return user queues
func (qs *Queues) MyQueue(ctx context.Context, isNeedTierState bool) error {
	user, ok := ctx.Value("user-token").(*jwt.UserToken)

	if !ok {
		return errors.New(errors.UserNotLogin)
	}
	exten := user.Properties["extensionNumber"]

	ag := new(agent.Agent)

	if err := ag.LoadAgentByExtension(ctx, exten); err != nil {
		return err
	}

	join := fmt.Sprintf("inner join %s ct on ct.call_center_queue_uuid = %s.call_center_queue_uuid AND ct.call_center_agent_uuid = '%s' ", consts.TiierrTableName, consts.QueueTableName, ag.UUID)

	if err := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.QueueTableName).Joins(join).Find(qs).Error; err != nil {
		return errors.NewByError(err)
	}

	if isNeedTierState {
		for i := 0; i < len(*qs); i++ {
			state := getTierState(ctx, (*qs)[i].QueueExtension, ag.UUID)
			(*qs)[i].State = state
		}
	}

	return nil

}

func getTierState(ctx context.Context, queueExtension, agent string) string {
	cmd := fmt.Sprintf("%s %s@%s", consts.TierListCMD, queueExtension, config.Get().CallCenter.Context)
	tires, _ := command.CMD2Dict(ctx, cmd, "", "|", false)

	for _, t := range tires {
		if t["agent"] == agent {
			return t["state"]
		}
	}

	return ""
}

func MyLoggedInQueues(ctx context.Context) (interface{}, error) {
	user, ok := ctx.Value("user-token").(*jwt.UserToken)

	if !ok {
		return nil, errors.New(errors.UserNotLogin)
	}
	ccAgent := user.Properties["cc_agent"]
	tires, err := command.CMD2Dict(ctx, consts.AllTierList, "", "|", false)
	if err != nil {
		return nil, err
	}
	queueExtensions := []string{}

	for i := 0; i < len(tires); i++ {
		if tires[i]["agent"] == ccAgent && tires[i]["state"] != consts.TierStandByState {
			queue := strings.Split(tires[i]["queue"], "@")[0]
			queueExtensions = append(queueExtensions, queue)
		}
	}

	if len(queueExtensions) == 0 {
		return nil, nil
	}

	qs := new(Queues)
	selectStr := "outbound_number, queue_name, queue_extension"
	if err := qs.ListBySelect(ctx, queueExtensions, selectStr); err != nil {
		return nil, errors.NewByError(err)
	}

	resp := make([]map[string]string, len(*qs))
	for i, v := range *qs {
		resp[i] = map[string]string{
			"queueName":          v.QueueName,
			"queueExtension":     v.QueueExtension,
			"outboundCallNumber": v.OutboundNumber,
		}
	}

	return resp, nil

}
