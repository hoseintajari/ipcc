package callforward

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/jwt"
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/config"
	calldata "company/ipcc/contactCenter/internal/domain/callData"
	"company/ipcc/contactCenter/internal/domain/command"
	"company/ipcc/contactCenter/internal/domain/consts"
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var (
	callForwardCollection = "call_forward"
)

// CallForward :
type CallForward struct {
	ID          primitive.ObjectID `bson:"_id"`
	Extension   string             `bson:"extension"`
	Name        string             `bson:"name"`
	ExtensionID string             `bson:"Id"`
	Blind       bool               `bson:"blind"`
	Type        string             `bson:"type"`
	CreatedAt   time.Time          `bson:"createdAt"`
}

// CallForwards :
type CallForwards []CallForward

// Upsert :
func (c *CallForward) Upsert(ctx context.Context) error {

	if c.duplicate(ctx) {
		return errors.New(errors.DuplicateCallForward)
	}

	if !c.ID.IsZero() {
		if err := db.GetDB().DefaultMongoConnection().UpdateOne(ctx, callForwardCollection, bson.M{"_id": c.ID}, bson.M{"$set": c}); err != nil {
			return errors.NewByError(err)
		}
		return nil
	}
	c.ID = primitive.NewObjectID()
	c.CreatedAt = time.Now()
	if err := db.GetDB().DefaultMongoConnection().InsertOne(ctx, callForwardCollection, c); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

// Get : get call forward
func (c *CallForward) Get(ctx context.Context) error {
	if err := db.GetDB().DefaultMongoConnection().FindOne(ctx, bson.M{"_id": c.ID}, callForwardCollection, c); err != nil {
		return errors.NewByError(err)
	}

	return nil
}

// Remove : remove call forward
func (c *CallForward) Remove(ctx context.Context) error {
	if err := db.GetDB().DefaultMongoConnection().DeleteOne(ctx, callForwardCollection, bson.M{"_id": c.ID}); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func (c *CallForward) duplicate(ctx context.Context) bool {
	q := bson.M{"extension": c.Extension}

	if !c.ID.IsZero() {
		q["_id"] = bson.M{"$ne": c.ID}
	}
	count, err := db.GetDB().DefaultMongoConnection().CountDocuments(ctx, callForwardCollection, q)

	if err != nil {
		return true
	}

	return count > 0
}

// List :
func (cs *CallForwards) List(ctx context.Context, search string, p *web.Pagination) error {
	queries := []bson.M{}

	if search != "" {
		queries = append(queries, bson.M{"extension": bson.M{"$regex": search}})
		queries = append(queries, bson.M{"name": bson.M{"$regex": search}})
	}
	q := bson.M{}
	if len(queries) > 0 {
		q["$or"] = queries
	}

	err := db.GetDB().DefaultMongoConnection().Find(ctx, q, callForwardCollection, p, cs)
	if err != nil {
		return errors.NewByError(err)
	}

	p.TotalCount, err = db.GetDB().DefaultMongoConnection().CountDocuments(ctx, callForwardCollection, q)
	if err != nil {
		return errors.NewByError(err)
	}

	return nil

}

// Transfer transfer call forward
func (c *CallForward) Transfer(ctx context.Context, destination, direction string) error {
	if err := c.Get(ctx); err != nil {
		return errors.NewByError(err)
	}
	token := ctx.Value("user-token")
	userToken, ok := token.(*jwt.UserToken)
	if !ok {
		return errors.New(errors.Unauthorized)
	}
	extensionNumber := userToken.Properties["extensionNumber"]

	channelUUID, err := getChannel(ctx, extensionNumber, destination)
	if err != nil {
		return errors.NewErrorf("channel not found in transfer : %s ", err.Error())
	}
	if c.Blind {
		if err := doTransfer(ctx, c.Extension, channelUUID); err != nil {
			return errors.NewByError(err)
		}
		return nil
	}

	if !c.hasFreeAgent(ctx) {
		return errors.New(errors.NoFreeAgentInQueue)
	}

	if err := doTransfer(ctx, c.Extension, channelUUID); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func makeSipForward(extension string) string {
	return fmt.Sprintf("sip:%s@%s", extension, config.Get().CallCenter.Context)
}

func (c *CallForward) hasFreeAgent(ctx context.Context) bool {

	wg := sync.WaitGroup{}
	wg.Add(2)
	var tierList, agentList []map[string]string
	var err1, err2 error
	go func() {
		defer wg.Done()
		cmd := fmt.Sprintf("%s %s@%s", consts.TierListCMD, c.Extension, config.Get().CallCenter.Context)
		tierList, err1 = command.CMD2Dict(ctx, cmd, "", "|", false)
	}()

	go func() {
		defer wg.Done()
		queue := fmt.Sprintf("%s@%s", c.Extension, config.Get().CallCenter.Context)
		agentList, err2 = command.CMD2Dict(ctx, consts.QueueAgentListCMD, queue, "|", false)
	}()

	wg.Wait()

	if err1 != nil {
		return false
	}
	if err2 != nil {
		return false
	}
	freeTier := []string{}
	for _, r := range tierList {
		if r["state"] == consts.TierWaitingState || r["state"] == consts.TierNoAnswerState || r["state"] == consts.TierReadyState {
			freeTier = append(freeTier, r["agent"])
		}
	}
	for _, a := range agentList {
		if a["status"] == consts.AgentAvailableStatus && findKey(a["name"], freeTier) {
			return true
		}
	}

	return false
}

func findKey(key string, keys []string) bool {
	for _, t := range keys {
		if t == key {
			return true
		}

	}

	return false
}

func doTransfer(ctx context.Context, extension, channelUUID string) error {
	c := &calldata.CallData{
		Count: 1,
		Type:  calldata.TransferToInternalCall,
	}

	go c.Insert(ctx, "")
	cmd := fmt.Sprintf("uuid_transfer %s %s", channelUUID, extension)
	_, err := command.CMD2Dict(ctx, cmd, "", "|", false)
	return err
}

func getChannel(ctx context.Context, extensionNumber, destination string) (string, error) {

	if config.Get().CallCenter.Gateway != "" {
		return getChannelProd(ctx, extensionNumber, destination)
	}

	return getChannelStage(ctx, extensionNumber, destination)
}

func getChannelProd(ctx context.Context, extensionNumber, destination string) (string, error) {
	cmd := fmt.Sprintf("show channels like %s", extensionNumber)

	resp, err := command.CMD2Dict(ctx, cmd, "", ",", false)
	if err != nil {
		return "", errors.NewByError(err)
	}
	uuid := ""
	for _, r := range resp {
		for _, v := range r {
			if strings.Contains(v, "external") {
				uuid = r["uuid"]
			}
		}
	}

	if uuid == "" {
		return "", errors.New("not found channel")
	}

	return uuid, nil
}

func getChannelStage(ctx context.Context, extensionNumber, destination string) (string, error) {
	cmd := fmt.Sprintf("show channels  like %s", destination)

	resp, err := command.CMD2Dict(ctx, cmd, "", ",", false)
	if err != nil {
		return "", errors.NewByError(err)
	}
	if len(resp) == 1 {
		return resp[0]["uuid"], nil
	}

	uuid := ""
	direction := "inbound"
	for _, r := range resp {
		if r["cid_num"] == extensionNumber {
			direction = "outbound"
		}
	}

	for _, r := range resp {
		if r["direction"] == direction {
			uuid = r["uuid"]
		}
	}

	if uuid == "" {
		return "", errors.New("not found channel")
	}

	return uuid, nil
}
