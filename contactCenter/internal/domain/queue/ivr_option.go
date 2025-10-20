package queue

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/contactCenter/config"
	"company/ipcc/contactCenter/internal/domain/consts"
	freeswitchdomain "company/ipcc/contactCenter/internal/domain/freeswitchDomain"
	"context"

	"github.com/google/uuid"
)

// IVRMenuOption is a struct that represents a IVRMenuOption
type IVRMenuOption struct {
	ID                       string `gorm:"column:ivr_menu_option_uuid;primaryKey"`
	IVRMenuUUID              string
	DomainUUID               string
	IVRMenuOptionDigits      string
	IVRMenuOptionAction      string
	IVRMenuOptionParam       string
	IVRMenuOptionEnabled     bool
	IVRMenuOptionOrder       int
	IVRMenuOptionDescription string
}

// TableName returns the table name
func (IVRMenuOption) TableName() string {
	return consts.IVRMenuOption
}

// IVRMenuOptions is a list of IVRMenuOption
type IVRMenuOptions []IVRMenuOption

// UpsertOption inserts or updates a ivr option
func (ivr IVRMenu) UpsertOption(ctx context.Context) error {
	domainUUID, err := freeswitchdomain.DomainUUID(ctx)
	if err != nil {
		return err
	}

	if err := ivr.removeAllOptions(ctx); err != nil {
		return err
	}
	if len(ivr.IVRMenuOptions) < 1 {
		return nil
	}
	for i := 0; i < len(ivr.IVRMenuOptions); i++ {
		ivr.IVRMenuOptions[i].IVRMenuUUID = ivr.ID
		ivr.IVRMenuOptions[i].DomainUUID = domainUUID
		ivr.IVRMenuOptions[i].ID = uuid.NewString()
		ivr.IVRMenuOptions[i].IVRMenuOptionParam += config.Get().CallCenter.Context
		ivr.IVRMenuOptions[i].IVRMenuOptionOrder = i
		ivr.IVRMenuOptions[i].IVRMenuOptionEnabled = true
	}

	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.IVRMenuOption)
	if err := dbConn.Create(ivr.IVRMenuOptions).Error; err != nil {
		return errors.NewByError(err)
	}

	return nil

}

// removeAllOptions removes all option from a ivr
func (ivr *IVRMenu) removeAllOptions(ctx context.Context) error {
	dbConn := db.GetSQLDB(ctx, config.Get().FusionDB.DBName).Table(consts.IVRMenuOption)
	if err := dbConn.Where("ivr_menu_uuid = ?", ivr.ID).Delete(&Tier{}).Error; err != nil {
		return errors.NewByError(err)
	}
	return nil
}
