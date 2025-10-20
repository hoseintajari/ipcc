package calldata

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/jwt"
	"company/ipcc/aecbase/log"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CallDataType string

var (
	callDataCollectionName = "call_data"
)

const (
	Listening              CallDataType = "listening"
	Conference             CallDataType = "conference"
	Guidance               CallDataType = "guidance"
	TransferToInternalCall CallDataType = "transfer_to_internal_call"
	TransferToOut          CallDataType = "transfer_to_out"
	HoldCall               CallDataType = "hold_call"
	InternalCall           CallDataType = "internal_call"
	TransferToAuto         CallDataType = "transfer_to_auto" //auto outbound
	InternalAppeal         CallDataType = "internal_appeal"
)

// CallData call info per agent
type CallData struct {
	ID                 primitive.ObjectID `bson:"_id"`
	UserID             string             `bson:"userId"`
	Extension          string             `bson:"extension"`
	Count              int                `bson:"count"`
	Type               CallDataType       `bson:"type"`
	Date               time.Time          `bson:"date"`
	CCAgent            string             `bson:"ccAgent"`
	SupervisorFullName string             `bson:"supervisorFullname"`
	SupervisorUserID   string             `bson:"supervisorUserId"`
}

func (c *CallData) Insert(ctx context.Context, userID string) {
	newCtx, cancel := context.WithTimeout(context.Background(), time.Second*2)
	defer cancel()
	newCtx = log.CopyContextVal(newCtx, ctx)
	c.Date = time.Now()
	if userID != "" && c.UserID == "" {
		c.UserID = userID
	}

	user, ok := newCtx.Value("user-token").(*jwt.UserToken)
	if ok && c.UserID == "" {
		c.UserID = user.ID
	}
	if c.Extension == "" && ok {
		c.Extension = user.Properties["extensionNumber"]
	}
	if c.CCAgent == "" && ok {
		c.CCAgent = user.Properties["cc_agent"]
	}
	if c.SupervisorFullName == "" && ok {
		c.SupervisorFullName = user.Properties["supervisorFullname"]
	}

	if c.SupervisorUserID == "" && ok {
		c.SupervisorUserID = user.Properties["supervisorId"]
	}
	c.ID = primitive.NewObjectID()
	newCtx = log.SetRequestBodyToLoggerContext(newCtx, c)
	if err := db.GetDB().DefaultMongoConnection().InsertOne(newCtx, callDataCollectionName, c); err != nil {
		newCtx = log.SetRequestBodyToLoggerContext(newCtx, err.Error())
		log.Error(newCtx, "error in log call data")
	}
}

func TodayCallDateCount(ctx context.Context, callDataType CallDataType) (int, error) {
	user, ok := ctx.Value("user-token").(*jwt.UserToken)
	if !ok {
		return 0, errors.New(errors.UserNotLogin)
	}

	extensionNumber := user.Properties["extensionNumber"]

	q := bson.M{"extension": extensionNumber, "type": callDataType}
	year, month, day := time.Now().Date()
	start := time.Date(year, month, day, 0, 0, 0, 0, time.Local)
	end := start.AddDate(0, 0, 1)
	q["date"] = bson.M{"$gte": start, "$lt": end}

	count, err := db.GetDB().ReportMongoConnection().CountDocuments(ctx, callDataCollectionName, q)

	return int(count), err
}
