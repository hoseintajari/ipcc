package ticket

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/ticketing/config"
	"company/ipcc/ticketing/internal/domain/subject"
	"context"
	"fmt"
	"net/http"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	delayCollectionName = "ticketDelay"
)

// TicketDelay :
type TicketDelay struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	SubjectL1ID string             `bson:"subjectL1ID"`
	SubjectL2ID string             `bson:"subjectL2ID" `
	SubjectL3ID string             `bson:"subjectL3ID"`
	Delay       int                `bson:"delay"`
}

// SLACalendar :
type SLACalendar struct {
	ID       int       `json:"-"`
	Name     string    `json:"name"`
	Subjects []Subject `json:"-"`
	Config   Config    `json:"config"`
}

// Config :
type Config struct {
	Goals      []SLAGoal  `json:"goals"`
	Definition Definition `json:"definition"`
}

// Definition :
type Definition struct {
	Start []StartCondition `json:"start"`
	// Pause        []interface{}    `json:"pause"`
	Stop         []StopCondition `json:"stop"`
	Inconsistent bool            `json:"inconsistent"`
}

// Subject :
type Subject struct {
	StatusID    string `json:"-" `
	StatusName  string `json:"-"`
	SubjectL1ID string `json:"-"`
	SubjectL2ID string `json:"-" `
	SubjectL3ID string `json:"-"`
	Duration    int    `json:"-"`
	CalendarID  int    `json:"-"`
	Delay       int    `json:"-"`
}

// StartCondition :
type StartCondition struct {
	PluginKey   string `json:"pluginKey"`
	FactoryKey  string `json:"factoryKey"`
	ConditionID string `json:"conditionId"`
	Type        string `json:"type"`
	Name        string `json:"name"`
	Missing     bool   `json:"missing"`
}

// StopCondition :
type StopCondition struct {
	PluginKey   string `json:"pluginKey"`
	FactoryKey  string `json:"factoryKey"`
	ConditionID string `json:"conditionId"`
	Type        string `json:"type"`
	Name        string `json:"name"`
	Missing     bool   `json:"missing"`
}

// SLAGoal :
type SLAGoal struct {
	JqlQuery     string `json:"jqlQuery"`
	Duration     int    `json:"duration,omitempty"`
	CalendarID   int    `json:"calendarId,omitempty"`
	DefaultGoal  bool   `json:"defaultGoal"`
	TimeMetricID int    `json:"timeMetricId"`
}

// SLAList :
type SLAList struct {
	TimeMetrics  []TimeMetric  `json:"timeMetrics"`
	CalendarRefs []CalendarRef `json:"calendarRefs"`
}

// CalendarRef :
type CalendarRef struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Default bool   `json:"default"`
}

// TimeMetric :
type TimeMetric struct {
	ProjectKey    string `json:"projectKey"`
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	CustomFieldID int64  `json:"customFieldId"`
	Config        Config `json:"config"`
}

// UpsertSLA :
func (f SLACalendar) UpsertSLA(ctx context.Context) error {

	if f.checkDuplication() {
		return errors.New(errors.DuplicateSLA)
	}
	slaConf := []SLAGoal{}
	stops := []StopCondition{}
	for _, s := range f.Subjects {
		tmp := []string{}
		if s.SubjectL1ID != "" {
			field := loadConfigCfByTitle(subjectL1IDKey)
			tmp = append(tmp, `"`+field.Title+`" `+field.Operation+" "+`"`+s.SubjectL1ID+`"`)
		}

		if s.SubjectL2ID != "" {
			field := loadConfigCfByTitle(subjectL2IDKey)
			tmp = append(tmp, `"`+field.Title+`" `+field.Operation+" "+`"`+s.SubjectL2ID+`"`)
		}

		if s.SubjectL3ID != "" {
			field := loadConfigCfByTitle(subjectL3IDKey)
			tmp = append(tmp, `"`+field.Title+`" `+field.Operation+" "+`"`+s.SubjectL3ID+`"`)
		}

		slaConf = append(slaConf, SLAGoal{
			JqlQuery:   strings.Join(tmp, " AND "),
			Duration:   s.Duration * 1000, //milliseconds
			CalendarID: s.CalendarID,
		})
		stops = append(stops, StopCondition{
			PluginKey:   pluginKey,
			FactoryKey:  stopFactoryKey,
			ConditionID: s.StatusID,
			Type:        "Stop",
			Name:        fmt.Sprint(stopName, s.StatusName),
		})
	}

	//add default goal
	slaConf = append(slaConf, SLAGoal{
		DefaultGoal: true})

	starts := []StartCondition{{
		PluginKey:   pluginKey,
		FactoryKey:  startFactoryKey,
		ConditionID: startConditionID,
		Type:        "Start",
		Name:        startName,
	}}
	conf := config.GetJira()
	method := http.MethodPost
	url := fmt.Sprintf(conf.JiraSLAAPI, conf.ProjectKey)
	if f.ID != 0 {
		method = http.MethodPut
		url = url + "/" + fmt.Sprintf("%d", f.ID)
	}
	headers := []string{"Content-Type", "application/json"}
	reqBody := SLACalendar{
		Name: slaName,
		Config: Config{
			Goals: slaConf,
			Definition: Definition{
				Start:        starts,
				Stop:         stops,
				Inconsistent: false,
			},
		},
	}
	if err := sendJiraRequest(ctx, method, url, reqBody, nil, headers...); err != nil {
		return errors.NewByError(err)
	}

	if err := f.upsertDelay(ctx); err != nil {
		return errors.NewByError(err)
	}
	return nil

}

// List :
func List(ctx context.Context) (map[string]interface{}, error) {
	conf := config.GetJira()
	url := fmt.Sprintf(conf.JiraSLAAPI, conf.ProjectKey)
	headers := []string{"Content-Type", "application/json"}
	tmp := new(SLAList)
	if err := sendJiraRequest(ctx, http.MethodGet, url, nil, tmp, headers...); err != nil {
		return nil, errors.NewByError(err)
	}

	subjects := subject.L1Slice{}

	if err := subjects.LoadAll(ctx, "ticket"); err != nil {
		return nil, errors.NewByError(err)
	}

	delays, err := delayList(ctx)
	if err != nil {
		return nil, errors.NewByError(err)
	}

	resp := make(map[string]interface{})

	resp["calendars"] = tmp.CalendarRefs
	slas := make([]map[string]interface{}, 0)
	for _, t := range tmp.TimeMetrics {
		if t.ProjectKey != conf.ProjectKey {
			continue
		}
		tmp := make(map[string]interface{})
		tmp["id"] = t.ID
		// tmp["name"] = strings.ReplaceAll(t.Name, slaPrefixName, "")
		tmp["name"] = t.Name
		tmp["customFieldId"] = t.CustomFieldID
		slaSubjects := make([]map[string]interface{}, 0)

		statuses, err := getAllStatus(ctx, t.Config)
		conditionList := getAllConditionList(t.Config)
		if err != nil {
			return nil, errors.NewByError(err)
		}
		for _, goal := range t.Config.Goals {
			if goal.DefaultGoal {
				continue
			}

			// conditionID := t.Config.Definition.Stop[i].ConditionID
			// statusName := ""
			// splitStatusName := strings.Split(t.Config.Definition.Stop[i].Name, stopName)
			// if len(splitStatusName) > 1 {
			// 	statusName = splitStatusName[1]

			// }
			calenderID := goal.CalendarID
			if calenderID == 0 {
				calenderID = -1
			}
			s := parseJQL(goal.JqlQuery, subjects)
			subjectL2, _ := s["subjectL2Id"].(string)
			status := findStatus(statuses, subjectL2, conditionList)

			s["calendarId"] = calenderID
			s["duration"] = goal.Duration / 1000
			s["statusId"] = status.ID
			s["statusName"] = status.Name
			s["delay"] = findDelay(delays, s)
			slaSubjects = append(slaSubjects, s)
		}
		tmp["subjects"] = slaSubjects
		slas = append(slas, tmp)
	}

	resp["slas"] = slas

	return resp, nil

}

func parseJQL(jql string, subjects subject.L1Slice) map[string]interface{} {
	jqls := strings.Split(jql, " AND ")
	s := map[string]interface{}{
		"subjectL1Id":   "",
		"subjectL1Name": "",
		"subjectL2Id":   "",
		"subjectL2Name": "",
		"subjectL3Id":   "",
		"subjectL3Name": "",
	}
	for _, j := range jqls {
		switch {
		case strings.Contains(j, subjectL1IDKey):
			id := findValue(j, subjectL1IDKey)
			s["subjectL1Id"] = id
			s["subjectL1Name"] = getSubjectTitle(subjects, id)
		case strings.Contains(j, subjectL2IDKey):
			id := findValue(j, subjectL2IDKey)
			s["subjectL2Id"] = id
			s["subjectL2Name"] = getSubjectTitle(subjects, id)
		case strings.Contains(j, subjectL3IDKey):
			id := findValue(j, subjectL3IDKey)
			s["subjectL3Id"] = id
			s["subjectL3Name"] = getSubjectTitle(subjects, id)
		}
	}

	return s
}

func findValue(jql, id string) string {
	field := loadConfigCfByTitle(id)
	tmp := strings.Split(jql, field.Operation)
	if len(tmp) > 1 {
		return strings.ReplaceAll(strings.TrimLeft(tmp[1], " "), `"`, "")
	}

	return ""
}

// RemoveSLA :
func RemoveSLA(ctx context.Context, id int) error {
	conf := config.GetJira()
	url := fmt.Sprintf(conf.JiraSLAAPI, conf.ProjectKey) + "/" + fmt.Sprint(id)
	headers := []string{"Content-Type", "application/json"}
	if err := sendJiraRequest(ctx, http.MethodDelete, url, nil, nil, headers...); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func getSLA(fields map[string]interface{}) any {
	for _, value := range fields {

		if !strings.Contains(fmt.Sprintf("%v", value), slaName) {
			continue
		}
		return value
	}

	return nil

}

// status => 1 : running , 2 : success , 3 : unsuccess
func slaJQL(name string, status uint) string {
	format := `"%s" %s %s `
	switch status {
	case 1:
		return fmt.Sprintf(format, name, "=", "running()")
	case 2:
		return fmt.Sprintf(format, name, "!=", "everBreached()")
	case 3:
		return fmt.Sprintf(format, name, "=", "breached()")
	default:
		return ""
	}
}

func (f SLACalendar) upsertDelay(ctx context.Context) error {

	for _, s := range f.Subjects {
		delay := TicketDelay{
			SubjectL1ID: s.SubjectL1ID,
			SubjectL2ID: s.SubjectL2ID,
			SubjectL3ID: s.SubjectL3ID,
			Delay:       s.Delay,
		}
		op := options.Update().SetUpsert(true)
		q := bson.M{"subjectL1ID": s.SubjectL1ID, "subjectL2ID": s.SubjectL2ID, "subjectL3ID": s.SubjectL3ID}
		err := db.GetDB().DefaultMongoConnection().UpdateOne(ctx, delayCollectionName, q, bson.M{"$set": delay}, op)
		if err != nil {
			return errors.NewByError(err)
		}

	}

	return nil

}

func loadDelay(ctx context.Context, subjectL1ID, subjectL2ID, subjectL3ID string) (int, error) {
	delay := new(TicketDelay)
	q := bson.M{"subjectL1ID": subjectL1ID, "subjectL2ID": subjectL2ID, "subjectL3ID": subjectL3ID}
	err := db.GetDB().DefaultMongoConnection().FindOne(ctx, q, delayCollectionName, delay)
	if err != nil {
		return 0, errors.NewByError(err)
	}

	return delay.Delay, nil
}

func delayList(ctx context.Context) ([]TicketDelay, error) {
	delays := []TicketDelay{}
	err := db.GetDB().DefaultMongoConnection().Find(ctx, bson.M{}, delayCollectionName, nil, &delays)
	if err != nil {
		return nil, errors.NewByError(err)
	}

	return delays, nil
}

func findDelay(delays []TicketDelay, s map[string]interface{}) int {
	for _, d := range delays {
		if d.SubjectL1ID == s["subjectL1Id"] && d.SubjectL2ID == s["subjectL2Id"] && d.SubjectL3ID == s["subjectL3Id"] {
			return d.Delay
		}
	}

	return 0
}

func delayForCreateTicket(ctx context.Context, f map[string]interface{}) int {
	q := bson.M{"subjectL1ID": f["subjectLevel1Id"], "subjectL2ID": f["subjectLevel2Id"], "subjectL3ID": f["subjectLevel3Id"]}

	delay := new(TicketDelay)
	err := db.GetDB().DefaultMongoConnection().FindOne(ctx, q, delayCollectionName, delay)
	if err != nil {
		return 0
	}

	return delay.Delay
}

func getAllStatus(ctx context.Context, config Config) (map[string][]Status, error) {
	statuses := []string{}
	for _, stop := range config.Definition.Stop {
		statuses = append(statuses, stop.ConditionID)
	}

	subjectLevel2Ids := subjectLevel2List(config)
	issueMap, err := subject.GetIssueTypes(ctx, subjectLevel2Ids)
	if err != nil {
		return nil, errors.NewByError(err)
	}

	allStatuses, err := GetProjectStatus(ctx, "")
	if err != nil {
		return nil, errors.NewByError(err)
	}

	resp := make(map[string][]Status)
	for subject, issueID := range issueMap {
		statuses := findStatusByIssueType(allStatuses, issueID)
		resp[subject] = statuses
	}

	return resp, nil

}

func subjectLevel2List(cnf Config) []primitive.ObjectID {
	resp := []primitive.ObjectID{}
	for _, goal := range cnf.Goals {
		jqls := strings.Split(goal.JqlQuery, " AND ")
		for _, j := range jqls {
			switch {
			case strings.Contains(j, subjectL2IDKey):
				id, err := primitive.ObjectIDFromHex(findValue(j, subjectL2IDKey))
				if err == nil {
					resp = append(resp, id)

				}
			}
		}
	}

	return resp

}

func findStatus(statuses map[string][]Status, subjectL2ID string, conditionList []string) Status {
	for _, s := range statuses[subjectL2ID] {
		for _, c := range conditionList {
			if c == s.ID {
				return s
			}
		}
	}

	return Status{}
}

func getAllConditionList(config Config) []string {
	resp := []string{}
	for _, stop := range config.Definition.Stop {
		resp = append(resp, stop.ConditionID)
	}

	return resp
}

func findStatusByIssueType(allStatuses []Status, issueID string) []Status {
	resp := []Status{}
	for _, status := range allStatuses {
		if status.IssueTypeID == issueID {
			resp = append(resp, status)
		}
	}

	return resp
}

func getSubjectTitle(subjects subject.L1Slice, id string) string {
	for _, s := range subjects {
		if s.ID.Hex() == id {
			return s.Title
		}
		for _, l2 := range s.Children {
			if l2.ID.Hex() == id {
				return l2.Title
			}
			for _, l3 := range l2.Children {
				if l3.ID.Hex() == id {
					return l3.Title
				}
			}
		}
	}

	return ""
}

func (f *SLACalendar) checkDuplication() bool {
	for i, s := range f.Subjects {
		for j, s2 := range f.Subjects {
			if i != j && s.SubjectL1ID == s2.SubjectL1ID && s.SubjectL2ID == s2.SubjectL2ID && s.SubjectL3ID == s2.SubjectL3ID {
				return true
			}
		}
	}
	return false
}
