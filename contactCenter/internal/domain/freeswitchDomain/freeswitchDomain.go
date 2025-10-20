package freeswitchdomain

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/consts"
	"context"
)

// DomainUUID  return our domain UUID
func DomainUUID(ctx context.Context) (string, error) {
	context := config.Get().CallCenter.Context
	var domain struct {
		UUID string `gorm:"column:domain_uuid"`
	}
	err := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.DomainTable).Where("domain_name = ? and domain_enabled = ?", context, true).Select("domain_uuid").Last(&domain).Error
	if err != nil {
		return "", errors.NewByError(err)
	}
	return domain.UUID, nil
}
