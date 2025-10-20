package user

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/validator"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// CreateUser :
type CreateUser struct {
	FullName             string             `json:"fullname" validate:"required,validstr"`
	Email                string             `json:"email" validate:"required"`
	MobileNumber         string             `json:"mobileNumber" validate:"required"`
	Password             string             `json:"password" validate:"required"`
	RoleIDs              []string           `json:"roleIds"`
	ExtensionUUID        string             `json:"extensionUUID"`
	IsScreenRecordEnable bool               `json:"isScreenRecordEnable"`
	SupervisorFullName   string             `json:"supervisorFullname"`
	SuperVisorUserID     primitive.ObjectID `json:"supervisorUserId"`
	AgentGroup           string             `json:"agentGroup"`
	AgentGroupID         string             `json:"agentGroupId"`
}

// UpdateUser :
type UpdateUser struct {
	ID                   primitive.ObjectID `json:"id" validate:"required"`
	FullName             string             `json:"fullname" validate:"required,validstr"`
	Email                string             `json:"email" validate:"required"`
	MobileNumber         string             `json:"mobileNumber" validate:"required"`
	Password             string             `json:"password"`
	RoleIDs              []string           `json:"roleIds"`
	ExtensionUUID        string             `json:"extensionUUID"`
	IsScreenRecordEnable *bool              `json:"isScreenRecordEnable"`
	SupervisorFullName   string             `json:"supervisorFullname"`
	SuperVisorUserID     primitive.ObjectID `json:"supervisorUserId"`
	AgentGroup           string             `json:"agentGroup"`
	AgentGroupID         string             `json:"agentGroupId"`
}

// Login :
type Login struct {
	Key      string `json:"key" validate:"required"`
	Password string `json:"password" validate:"required"`
}

// ChangePasswordByAdmin :
type ChangePasswordByAdmin struct {
	Password string             `json:"password" validate:"required"`
	ID       primitive.ObjectID `json:"id" validate:"required"`
}

type ChangePassword struct {
	Password string `json:"passsword" validate:"required,min=6"`
}

type updateExtension struct {
	UUID string `json:"uuid"`
}

type updateExtensionByAdmin struct {
	UUID string             `json:"uuid"`
	ID   primitive.ObjectID `json:"id" validate:"required"`
}

func (f *Login) validate() error {
	return validator.ValidateStruct(f)
}

func (f ChangePassword) validate() error {
	return validator.ValidateStruct(f)
}

func (f *ChangePasswordByAdmin) validate() error {
	return validator.ValidateStruct(f)
}

func (f *CreateUser) validate() error {
	err := validator.ValidateStruct(f)

	if err != nil {
		return err
	}

	if !validator.ValidateEmail(f.Email) {
		return errors.New(errors.WrongEmail)
	}

	if !validator.ValidateMobile(f.MobileNumber) {
		return errors.New(errors.WrongMobileNumber)
	}

	return nil
}

func (f *UpdateUser) validate() error {
	err := validator.ValidateStruct(f)

	if err != nil {
		return err
	}

	if !validator.ValidateEmail(f.Email) {
		return errors.New(errors.WrongEmail)
	}

	if !validator.ValidateMobile(f.MobileNumber) {
		return errors.New(errors.WrongMobileNumber)
	}

	return nil
}

func validateID(idStr string) (primitive.ObjectID, error) {
	return primitive.ObjectIDFromHex(idStr)
}

func (f *updateExtension) validate() error {
	return validator.ValidateStruct(f)
}

func (f *updateExtensionByAdmin) validate() error {
	return validator.ValidateStruct(f)
}
