package queue

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/consts"
	freeswitchdomain "company/ipcc/contactCenter/internal/domain/freeswitchDomain"
	"context"
	"fmt"
	"html"
	"strconv"
	"strings"
)

// DialPlan is a struct that represents a dialplan
type DialPlan struct {
	ID               string `gorm:"column:dialplan_uuid;primaryKey"`
	DomainUUID       string `gorm:"column:domain_uuid"`
	AppUUID          string
	DialplanName     string
	DialplanContext  string
	DialplanNumber   string
	DialplanContinue string
	DialplanXML      string
	DialplanOrder    int
	DialplanEnabled  string
}

// Upsert inserts or updates a dialplan
func (d *DialPlan) Upsert(ctx context.Context) error {
	var err error
	d.DomainUUID, err = freeswitchdomain.DomainUUID(ctx)
	if err != nil {
		return err
	}

	d.AppUUID = config.Get().CallCenter.AppUUID
	d.DialplanContext = config.Get().CallCenter.Context
	d.DialplanContinue = "false"
	d.DialplanEnabled = "true"
	d.DialplanOrder = 230
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.DialPlanTable)

	_ = dbConn.Where("dialplan_context = ? AND dialplan_number = ? ", d.DialplanContext, d.DialplanNumber).Delete(&DialPlan{}).Error
	if err := dbConn.Create(d).Error; err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func (q *Queue) generateXML(queueID, dialplanUUID string) string {
	exportVariables := "call_center_queue_uuid,sip_h_Alert-Info,hold_music"
	dialplanXML := fmt.Sprintf("<extension name=\"%s\" continue=\"\" uuid=\"%s\">\n", sanitize(q.QueueName), sanitize(dialplanUUID))
	dialplanXML += "	<condition field=\"destination_number\" expression=\"^([^#]+#)(.*)$\" break=\"never\">\n"
	dialplanXML += "		<action application=\"set\" data=\"caller_id_name=$2\"/>\n"
	dialplanXML += "	</condition>\n"
	dialplanXML += fmt.Sprintf("	<condition field=\"destination_number\" expression=\"^(callcenter\\+)?%s$\">\n", sanitize(q.QueueExtension))
	dialplanXML += "		<action application=\"answer\" data=\"\"/>\n"

	if queueID != "" {
		dialplanXML += fmt.Sprintf("		<action application=\"set\" data=\"call_center_queue_uuid=%s\"/>\n", sanitize(queueID))
	}
	if q.QueueExtension != "" {
		dialplanXML += fmt.Sprintf("		<action application=\"set\" data=\"queue_extension=%s\"/>\n", sanitize(q.QueueExtension))
	}

	dialplanXML += fmt.Sprintf("		<action application=\"set\" data=\"cc_export_vars=${cc_export_vars},%s\"/>\n", exportVariables)
	dialplanXML += "		<action application=\"set\" data=\"hangup_after_bridge=false\"/>\n"

	if q.QueueTimeBaseScoreSec != 0 {
		dialplanXML += fmt.Sprintf("		<action application=\"set\" data=\"cc_base_score=%s\"/>\n", sanitize(strconv.Itoa(q.QueueTimeBaseScoreSec)))
	}
	if q.QueueGreeting != "" {
		dialplanXML += "		<action application=\"sleep\" data=\"1000\"/>\n"
		greetingArray := strings.Split(q.QueueGreeting, ":")
		if len(greetingArray) == 1 {
			dialplanXML += fmt.Sprintf("		<action application=\"playback\" data=\"%s\"/>\n", sanitize(q.QueueGreeting))
		} else {
			if greetingArray[0] == "say" || greetingArray[0] == "tone_stream" || greetingArray[0] == "phrase" {
				dialplanXML += fmt.Sprintf("		<action application=\"%s\" data=\"%s\"/>\n", sanitize(greetingArray[0]), sanitize(greetingArray[1]))
			}
		}
	}
	if q.QueueCidPrefix != nil {
		dialplanXML += fmt.Sprintf("		<action application=\"set\" data=\"effective_caller_id_name=%s#${caller_id_name}\"/>\n", sanitize(*q.QueueCidPrefix))
	}
	if q.QueueCCExitKeys != "" {
		dialplanXML += fmt.Sprintf("		<action application=\"set\" data=\"cc_exit_keys=%s\"/>\n", sanitize(q.QueueCCExitKeys))
	}

	dialplanXML += fmt.Sprintf("		<action application=\"callcenter\" data=\"%s@%s\"/>\n", sanitize(q.QueueExtension), config.Get().CallCenter.Context)

	if q.QueueExtraConfig != nil {
		dialplanXML += *q.QueueExtraConfig
	}

	dialplanXML += "	</condition>\n"
	dialplanXML += "</extension>"

	return dialplanXML
}

func sanitize(input string) string {
	return html.EscapeString(input)
}

func (q *Queue) removeDialPlan(ctx context.Context) error {
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.DialPlanTable)
	if err := dbConn.Where("dialplan_uuid = ? ", q.DialplanUUID).Delete(&DialPlan{}).Error; err != nil {
		return errors.NewByError(err)
	}
	return nil

}

func (ivr *IVRMenu) generateXML(ivrID, dialplanID string) string {
	dialplanXML := "<extension name=\"" + sanitize(ivr.IVRMenuName) + "\" continue=\"false\" uuid=\"" + sanitize(dialplanID) + "\">\r\n"
	dialplanXML += "	<condition field=\"destination_number\" expression=\"^" + sanitize(ivr.IVRMenuExtension) + "$\">\r\n"
	dialplanXML += "		<action application=\"ring_ready\" data=\"\"/>\r\n"
	dialplanXML += "		<action application=\"answer\" data=\"\"/>\r\n"

	dialplanXML += "		<action application=\"sleep\" data=\"1000\"/>\r\n"
	dialplanXML += "		<action application=\"set\" data=\"hangup_after_bridge=true\"/>\r\n"
	if ivr.IVRMenuRingback != "" {
		dialplanXML += "		<action application=\"set\" data=\"ringback=" + ivr.IVRMenuRingback + "\"/>\r\n"
	}
	if ivr.IVRMenuLanguage != "" {
		dialplanXML += "		<action application=\"set\" data=\"sound_prefix=$${sounds_dir}/" + sanitize(ivr.IVRMenuLanguage) + "/" + sanitize(ivr.IVRMenuDialect) + "/" + sanitize(ivr.IVRMenuVoice) + "\" inline=\"true\"/>\r\n"
		dialplanXML += "		<action application=\"set\" data=\"default_language=" + sanitize(ivr.IVRMenuLanguage) + "\" inline=\"true\"/>\r\n"
		dialplanXML += "		<action application=\"set\" data=\"default_dialect=" + sanitize(ivr.IVRMenuDialect) + "\" inline=\"true\"/>\r\n"
		dialplanXML += "		<action application=\"set\" data=\"default_voice=" + sanitize(ivr.IVRMenuVoice) + "\" inline=\"true\"/>\r\n"
	}
	if ivr.IVRMenuRingback != "" {
		dialplanXML += "		<action application=\"set\" data=\"transfer_ringback=" + ivr.IVRMenuRingback + "\"/>\r\n"
	}
	dialplanXML += "		<action application=\"set\" data=\"ivr_menu_uuid=" + sanitize(ivrID) + "\"/>\r\n"
	dialplanXML += "		<action application=\"ivr\" data=\"" + sanitize(ivrID) + "\"/>\r\n"
	if ivr.IVRMenuExitAPP != "" {
		dialplanXML += "		<action application=\"" + sanitize(ivr.IVRMenuExitAPP) + "\" data=\"" + sanitize(ivr.IVRMenuExitAPP) + "\"/>\r\n"
	}

	// dialplanXML += `		<action application="hangup" data=""/>` + "\n"

	dialplanXML += "	</condition>\r\n"
	dialplanXML += "</extension>"

	return dialplanXML
}

func (ivr *IVRMenu) removeDialPlan(ctx context.Context) error {
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.DialPlanTable)
	if err := dbConn.Where("dialplan_uuid = ? ", ivr.DialplanUUID).Delete(&DialPlan{}).Error; err != nil {
		return errors.NewByError(err)
	}
	return nil

}
