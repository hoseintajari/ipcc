package queue

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/command"
	"company/ipcc/contactCenter/internal/domain/consts"
	freeswitchdomain "company/ipcc/contactCenter/internal/domain/freeswitchDomain"
	"context"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// Tier is a struct that represents a tier  in a queue
type Tier struct {
	ID           string `gorm:"column:call_center_tier_uuid;primaryKey"`
	DomainUUID   string `gorm:"column:domain_uuid"`
	QueueUUID    string `gorm:"column:call_center_queue_uuid"`
	AgentUUID    string `gorm:"column:call_center_agent_uuid"`
	AgentName    string `gorm:"column:agent_name"`
	TierLevel    int    `gorm:"column:tier_level"`
	TierPosition int    `gorm:"column:tier_position"`
}

// TableName returns the table name
func (Tier) TableName() string {
	return consts.TiierrTableName
}

// UpsertTier inserts or updates a tier
func (q *Queue) UpsertTier(ctx context.Context, newTiers, removedTiers []Tier) error {
	domainUUID, err := freeswitchdomain.DomainUUID(ctx)
	if err != nil {
		return err
	}

	if err := removeTierFromFreeSwitch(ctx, q.QueueExtension, removedTiers); err != nil {
		return err
	}

	if err := removeTiers(ctx, q.ID, removedTiers); err != nil {
		return err
	}
	if len(newTiers) < 1 {
		return nil
	}

	for i := 0; i < len(newTiers); i++ {
		newTiers[i].QueueUUID = q.ID
		newTiers[i].DomainUUID = domainUUID
		newTiers[i].ID = uuid.NewString()
	}

	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.TiierrTableName)
	if err := dbConn.Create(newTiers).Error; err != nil {
		return errors.NewByError(err)
	}

	return addTierToFreeSwitch(ctx, q.QueueExtension, newTiers)
}

// removeAllTiers removes all tiers from a queue
func (q *Queue) removeAllTiers(ctx context.Context) error {
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.TiierrTableName)
	if err := dbConn.Where("call_center_queue_uuid = ?", q.ID).Delete(&Tier{}).Error; err != nil {
		return errors.NewByError(err)
	}
	return nil
}

// removeTiers removes  tiers from a queue
func removeTiers(ctx context.Context, queueID string, tiers []Tier) error {
	if len(tiers) < 1 {
		return nil
	}
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.TiierrTableName)
	agentUUID := []string{}
	for _, t := range tiers {
		agentUUID = append(agentUUID, t.AgentUUID)
	}
	if err := dbConn.Where("call_center_agent_uuid IN (?) AND call_center_queue_uuid = ?", agentUUID, queueID).Delete(&Tier{}).Error; err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func (q *Queue) removeTierFromFreeSwitch(ctx context.Context) error {
	tiers := []Tier{}
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.TiierrTableName)
	if err := dbConn.Where("call_center_queue_uuid = ?", q.ID).Find(&tiers).Error; err != nil {
		return errors.NewByError(err)
	}
	for _, t := range tiers {
		cmd := "callcenter_config tier del "
		args := q.QueueExtension + "@" + config.Get().CallCenter.Context + " " + t.AgentUUID
		if err := command.RunCommand(ctx, cmd, args); err != nil {
			return err
		}
	}

	return nil
}

func removeTierFromFreeSwitch(ctx context.Context, queueExtension string, tiers []Tier) error {
	cmd := "callcenter_config tier del "
	for i := 0; i < len(tiers); i++ {
		args := queueExtension + "@" + config.Get().CallCenter.Context + " " + tiers[i].AgentUUID
		if err := command.RunCommand(ctx, cmd, args); err != nil {
			return err
		}
	}

	return nil
}

func (q *Queue) addTierToFreeSwitch(ctx context.Context) error {
	for _, tier := range q.Tier {
		cmd := "callcenter_config tier add "
		args := q.QueueExtension + "@" + config.Get().CallCenter.Context + " " + tier.AgentUUID + " " + strconv.Itoa(tier.TierLevel) + " " + strconv.Itoa(tier.TierPosition)
		if err := command.RunCommand(ctx, cmd, args); err != nil && !strings.Contains(err.Error(), "already exists") {
			return err
		}
		cmd = "callcenter_config tier set level "
		args = q.QueueExtension + "@" + config.Get().CallCenter.Context + " " + tier.AgentUUID + " " + strconv.Itoa(tier.TierLevel)
		if err := command.RunCommand(ctx, cmd, args); err != nil {
			return err
		}
		cmd = "callcenter_config tier set position "
		args = q.QueueExtension + "@" + config.Get().CallCenter.Context + " " + tier.AgentUUID + " " + strconv.Itoa(tier.TierPosition)
		if err := command.RunCommand(ctx, cmd, args); err != nil {
			return err
		}

		cmd = "callcenter_config tier set state "
		args = q.QueueExtension + "@" + config.Get().CallCenter.Context + " " + tier.AgentUUID + " " + consts.TierStandByState
		if err := command.RunCommand(ctx, cmd, args); err != nil {
			return err
		}
	}

	return nil
}

func addTierToFreeSwitch(ctx context.Context, queueExtension string, newTiers []Tier) error {
	for _, tier := range newTiers {
		cmd := "callcenter_config tier add "
		args := queueExtension + "@" + config.Get().CallCenter.Context + " " + tier.AgentUUID + " " + strconv.Itoa(tier.TierLevel) + " " + strconv.Itoa(tier.TierPosition)
		if err := command.RunCommand(ctx, cmd, args); err != nil && !strings.Contains(err.Error(), "already exists") {
			return err
		}
		cmd = "callcenter_config tier set level "
		args = queueExtension + "@" + config.Get().CallCenter.Context + " " + tier.AgentUUID + " " + strconv.Itoa(tier.TierLevel)
		if err := command.RunCommand(ctx, cmd, args); err != nil {
			return err
		}
		cmd = "callcenter_config tier set position "
		args = queueExtension + "@" + config.Get().CallCenter.Context + " " + tier.AgentUUID + " " + strconv.Itoa(tier.TierPosition)
		if err := command.RunCommand(ctx, cmd, args); err != nil {
			return err
		}

		cmd = "callcenter_config tier set state "
		args = queueExtension + "@" + config.Get().CallCenter.Context + " " + tier.AgentUUID + " " + consts.TierStandByState
		if err := command.RunCommand(ctx, cmd, args); err != nil {
			return err
		}
	}

	return nil
}

func (oldQueue *Queue) newTiers(newQueue *Queue) ([]Tier, []Tier) {
	var newTiers []Tier
	var removeTiers []Tier
	for _, newTier := range newQueue.Tier {
		if !oldQueue.isTierExist(newTier) {
			newTiers = append(newTiers, newTier)
		}
	}
	for _, oldTier := range oldQueue.Tier {
		if !newQueue.isTierExist(oldTier) {
			removeTiers = append(removeTiers, oldTier)
		}
	}
	return newTiers, removeTiers
}

func (q *Queue) isTierExist(tier Tier) bool {
	for _, t := range q.Tier {
		if t.AgentUUID == tier.AgentUUID {
			return true
		}
	}
	return false
}
