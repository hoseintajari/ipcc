package user

import (
	"company/ipcc/AAA/config"
	"company/ipcc/AAA/internal/integration/grpc/client"

	"company/ipcc/aecbase/auth"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/log"
	"company/ipcc/aecbase/web"
	"context"

	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	userCollectionName   = "users"
	extensionNumberKey   = "extensionNumber"
	extensionPasswordKey = "extensionP"
)

const (
	extensionPasswordEncryptionKey = "jksle1@jffflksl3dsdjbFD$R@#DDCsd"
)

// User :
type User struct {
	ID                   primitive.ObjectID `bson:"_id"`
	FullName             string             `bson:"fullname"`
	Password             string             `bson:"password,omitempty"`
	Email                string             `bson:"email" `
	MobileNumber         string             `bson:"mobileNumber"`
	CreatedAt            time.Time          `bson:"createdAt"`
	IsAdmin              bool               `bson:"isAdmin"`
	LastLogin            time.Time          `bson:"lastLogin"`
	ExtensionUUID        string             `bson:"extensionUUID"`
	IsScreenRecordEnable bool               `bson:"isScreenRecordEnable"`
	SupervisorFullName   string             `bson:"supervisorFullName"`
	SupervisorUserID     primitive.ObjectID `bson:"supervisorUserId"`
	AgentUUID            string             `bson:"agentUUID"`
	ExtensionNumber      string             `bson:"extensionNumber"`
	AgentGroupID         string             `bson:"agentGroupId"`
	AgentGroup           string             `bson:"agentGroup"`
	// ExtensionNumber   string             `bson:"extensionNumber"`
	// ExtensionPassword string             `bson:"extensionPassword"`
}

type AgentOpenStatus struct {
	UserID      string    `json:"userId"`
	Reason      string    `json:"reason"`
	Type        string    `json:"type"`
	RequestTime time.Time `json:"requestTime"`
	Start       time.Time `json:"start"`
	End         time.Time `json:"end"`
	Duration    int64     `json:"duration"`
}

// Extension :
type Extension struct {
	ExtensionNumber   string `bson:"extensionNumber"`
	ExtensionPassword string `bson:"extensionPassword"`
	ExtensionUUID     string `bson:"extensionUUID"`
}

// Users :
type Users []User

// CreateUserIndex :
func CreateUserIndex(ctx context.Context) {
	t := time.Now()
	indexes := []mongo.IndexModel{
		{
			Keys: bson.M{"email": 1},
		},
		{
			Keys: bson.M{"createdAt": -1},
		},
		{
			Keys: bson.M{"mobileNumber": 1},
		},
	}
	if err := db.GetDB().DefaultMongoConnection().CreateIndex(context.Background(), userCollectionName, indexes); err != nil {
		ctx := log.NewContextWithValue(context.Background(), indexes, "error create index for users ", "", 500, "", "", log.GetTypeValueDomain(), "", "backend", "", "", t)
		log.Error(ctx, err.Error())
	}
}

// isEmailOrMobileNumberDuplicate checks if the given email or mobile number already exists in the database.
// It takes two parameters, email and mobileNumber, both of type string.
// It returns a boolean value indicating whether the email or mobile number is a duplicate or not.
func isEmailOrMobileNumberDuplicate(ctx context.Context, email, mobileNumber string, id primitive.ObjectID) bool {
	q := []bson.M{}
	if email != "" {
		q = append(q, bson.M{"email": email})
	}
	if mobileNumber != "" {
		q = append(q, bson.M{"mobileNumber": mobileNumber})
	}
	filter := bson.M{"$or": q}

	if !id.IsZero() {
		filter["_id"] = bson.M{"$ne": id}
	}

	count, err := db.GetDB().DefaultMongoConnection().CountDocuments(ctx, userCollectionName, filter)
	if err != nil || count > 0 {
		return true
	}
	return false
}

func isExtensionDuplicate(ctx context.Context, id primitive.ObjectID, extensionUUID string) bool {
	if extensionUUID == "" {
		return false
	}

	q := bson.M{"extensionUUID": extensionUUID}

	if !id.IsZero() {
		q["_id"] = bson.M{"$ne": id}
	}

	count, err := db.GetDB().DefaultMongoConnection().CountDocuments(ctx, userCollectionName, q)

	if err != nil || count > 0 {
		return true
	}
	return false
}

// Create creates a new user in the system.
// It checks if the email or mobile number is already duplicate and returns an error if so.
// It sets the CreatedAt field to the current time.
// It inserts the user into the user collection in the database.
// Returns an error if there was a problem inserting the user.
func (v *User) Create(ctx context.Context) (string, error) {
	if isEmailOrMobileNumberDuplicate(ctx, v.Email, v.MobileNumber, primitive.NilObjectID) {
		return "", errors.New(errors.DuplicateEmailOrMobile)
	}

	if isExtensionDuplicate(ctx, v.ID, v.ExtensionUUID) {
		return "", errors.New(errors.ExtensionDuplicate)
	}

	v.CreatedAt = time.Now()
	v.ID = primitive.NewObjectID()
	v.Password = auth.MakePassword(v.Password)
	if v.ExtensionUUID != "" {
		ex, err := getExtensionByID(ctx, v.ExtensionUUID)
		if err != nil {
			return "", errors.NewByError(err)
		}
		v.ExtensionNumber = ex.ExtensionNumber

		agent, err := client.UpsertAgent(ctx, v.FullName, v.ID.Hex(), ex.ExtensionNumber)
		if err != nil {
			return "", errors.NewByError(err)
		}

		v.AgentUUID = agent.AgentUUID
	}
	if err := (db.GetDB().DefaultMongoConnection().InsertOne(ctx, userCollectionName, v)); err != nil {
		return "", errors.NewByError(err)

	}

	return v.ID.Hex(), nil
}

// FindByID :
func (v *User) FindByID(ctx context.Context, id primitive.ObjectID) error {
	q := bson.M{"_id": id}
	if err := (db.GetDB().DefaultMongoConnection().FindOne(ctx, q, userCollectionName, v)); err != nil {
		return errors.NewByError(err)
	}

	return nil
}

// FindUserAndExtensionByID find user from db and extension from contact center service:
func (v *User) FindUserAndExtensionByID(ctx context.Context, id primitive.ObjectID) (string, string, error) {
	q := bson.M{"_id": id}

	if err := db.GetDB().DefaultMongoConnection().FindOne(ctx, q, userCollectionName, v); err != nil {
		return "", "", errors.NewByError(err)
	}

	ex, err := getExtensionByID(ctx, v.ExtensionUUID)
	if err != nil {
		ctx = log.SetResponseBodyToLoggerContext(ctx, fmt.Sprintf("error getting extension by id: %s", v.ExtensionUUID))
		log.Error(ctx, err.Error())
		return "", "", nil //no need return error
	}

	return ex.ExtensionNumber, ex.ExtensionPassword, nil
}

// UpdateUser :
func (v *User) UpdateUser(ctx context.Context) error {
	if isEmailOrMobileNumberDuplicate(ctx, v.Email, v.MobileNumber, v.ID) {
		return errors.New(errors.DuplicateEmailOrMobile)
	}
	if isExtensionDuplicate(ctx, v.ID, v.ExtensionUUID) {
		return errors.New(errors.ExtensionDuplicate)
	}
	if v.Password != "" {
		v.Password = auth.MakePassword(v.Password)
	}
	tmp := new(User)

	if err := tmp.FindByID(ctx, v.ID); err != nil {
		return errors.NewByError(err)
	}

	if (v.ExtensionUUID != tmp.ExtensionUUID) || ((v.AgentUUID == "" || v.ExtensionNumber == "") && v.ExtensionUUID != "") {
		ex, err := getExtensionByID(ctx, v.ExtensionUUID)
		if err != nil {
			return errors.NewByError(err)
		}
		v.ExtensionNumber = ex.ExtensionNumber
		if v.ExtensionUUID != "" {
			agent, err := client.UpsertAgent(ctx, v.FullName, v.ID.Hex(), ex.ExtensionNumber)
			if err != nil {
				return errors.NewByError(err)
			}
			v.AgentUUID = agent.AgentUUID
		}

	}

	if err := (v.update(ctx)); err != nil {
		return errors.NewByError(err)
	}

	return nil
}

func (v *User) update(ctx context.Context) error {
	if err := (db.GetDB().DefaultMongoConnection().UpdateOne(ctx, userCollectionName, bson.M{"_id": v.ID}, bson.M{"$set": v})); err != nil {
		return errors.NewByError(err)
	}
	return nil

}

// List :
func (vs *Users) List(ctx context.Context, pagination *web.Pagination, search string) error {
	q := bson.M{}

	if search != "" {
		q["$or"] = []bson.M{
			{"fullname": bson.M{"$regex": search}},
			{"mobileNumber": bson.M{"$regex": search}},
			{"email": bson.M{"$regex": search}},
		}
	}

	err := db.GetDB().DefaultMongoConnection().Find(ctx, q, userCollectionName, pagination, vs)
	if err != nil {
		return errors.NewByError(err)
	}

	count, err := db.GetDB().DefaultMongoConnection().CountDocuments(ctx, userCollectionName, q)
	if err != nil {
		return errors.NewByError(err)
	}
	pagination.TotalCount = count
	return nil
}

// List :
func (vs *Users) ListForContactCenter(ctx context.Context, userIDs []primitive.ObjectID, hasExtension bool, limit, offset int64) (int64, error) {
	q := bson.M{}
	if len(userIDs) > 0 {
		q["_id"] = bson.M{"$in": userIDs}
	}
	if hasExtension {
		q["extensionUUID"] = bson.M{"$ne": ""}
	}
	op := options.Find().SetProjection(bson.M{
		"fullname":           1,
		"extensionUUID":      1,
		"supervisorFullName": 1,
		"_id":                1,
		"supervisorUserId":   1,
		"agentUUID":          1,
		"extensionNumber":    1,
	})
	if limit != 0 {
		op.SetLimit(limit)
		op.SetSkip(offset)
	}
	op.SetSort(bson.M{"lastLogin": -1})
	err := db.GetDB().ReportMongoConnection().Find(ctx, q, userCollectionName, nil, vs, op)
	if err != nil {
		return 0, errors.NewByError(err)
	}

	if limit != 0 {
		count, err := db.GetDB().ReportMongoConnection().CountDocuments(ctx, userCollectionName, q)
		if err != nil {
			return 0, errors.NewByError(err)
		}
		return count, nil
	}
	return 0, nil
}

// Delete delete user by id
func (v *User) Delete(ctx context.Context) error {
	q := bson.M{"_id": v.ID}

	if err := (db.GetDB().DefaultMongoConnection().DeleteOne(ctx, userCollectionName, q)); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

// ChangePassword change user password
func (v *User) ChangePassword(ctx context.Context, password string) error {
	if err := v.FindByID(ctx, v.ID); err != nil {
		return errors.NewByError(err)
	}

	v.Password = auth.MakePassword(password)

	if err := (v.update(ctx)); err != nil {
		return errors.NewByError(err)
	}

	return nil
}

// CreateAdminUsers :
func CreateAdminUsers() {
	ctx := context.Background()
	for _, a := range config.Get().AdminUsers {
		u := User{
			FullName:     a.FullName,
			Email:        a.Email,
			MobileNumber: a.MobileNumber,
			IsAdmin:      a.IsAdmin,
			Password:     a.Password,
		}
		err := u.FindByKey(ctx, a.Email)
		if err == nil {
			continue
		}
		err = u.FindByKey(ctx, a.MobileNumber)
		if err == nil {
			continue
		}
		u.Create(ctx)
	}
}

// FindByKey : find user by mobile or email
func (v *User) FindByKey(ctx context.Context, key string) error {
	q := bson.M{"$or": []bson.M{
		{"email": key},
		{"mobileNumber": key},
	}}

	if err := db.GetDB().DefaultMongoConnection().FindOne(ctx, q, userCollectionName, v); err != nil {
		return errors.NewByError(err)
	}

	return nil
}

// UpdateScreenRecord : toggle isScreenRecordEnable
func (v *User) UpdateScreenRecord(ctx context.Context) error {
	if err := v.FindByID(ctx, v.ID); err != nil {
		return errors.NewByError(err)
	}

	if err := (db.GetDB().DefaultMongoConnection().UpdateOne(ctx, userCollectionName, bson.M{"_id": v.ID}, bson.M{"$set": bson.M{"isScreenRecordEnable": !v.IsScreenRecordEnable}})); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func (us *Users) GetSupervisors(ctx context.Context, agentUUIDs []string) error {
	q := bson.M{"agentUUID": bson.M{"$in": agentUUIDs}}
	op := options.Find().SetProjection(bson.M{"_id": 1, "supervisorFullName": 1, "fullname": 1, "supervisorUserId": 1, "agentUUID": 1})

	if err := (db.GetDB().ReportMongoConnection().Find(ctx, q, userCollectionName, nil, us, op)); err != nil {
		return errors.NewByError(err)
	}

	return nil
}

func (us *Users) GetOpenStatus(ctx context.Context) ([]AgentOpenStatus, error) {
	userIDs := []string{}
	for i := 0; i < len(*us); i++ {
		userIDs = append(userIDs, (*us)[i].ID.Hex())
	}

	if len(userIDs) == 0 {
		return nil, nil
	}

	tmp, err := client.GetUserOpenStatus(ctx, userIDs)
	if err != nil {
		return nil, errors.NewByError(err)
	}

	resp := []AgentOpenStatus{}
	for i := 0; i < len(tmp.UserOpenStatuses); i++ {
		resp = append(resp, AgentOpenStatus{
			UserID:      tmp.UserOpenStatuses[i].UserId,
			Reason:      tmp.UserOpenStatuses[i].Reason,
			Type:        tmp.UserOpenStatuses[i].Type,
			RequestTime: tmp.UserOpenStatuses[i].RequestTime.AsTime(),
			Start:       tmp.UserOpenStatuses[i].Start.AsTime(),
			End:         tmp.UserOpenStatuses[i].End.AsTime(),
		})
	}

	return resp, nil
}
