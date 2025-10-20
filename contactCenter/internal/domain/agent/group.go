package agent

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/web"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var (
	agentGroupCollectionName = "agent_groups"
)

type AgentGroup struct {
	ID        primitive.ObjectID `bson:"_id"`
	Value     string
	CreatedAt time.Time `bson:"createdAt,omitempty"`
}

type AgentGroups []AgentGroup

func (r *AgentGroup) Upsert(ctx context.Context) error {

	if r.isDuplicate(ctx) {
		return errors.New(errors.DuplicateAgentGroup)
	}

	if !r.ID.IsZero() {
		if err := db.GetDB().DefaultMongoConnection().UpdateOne(ctx, agentGroupCollectionName, bson.M{"_id": r.ID}, bson.M{"$set": r}); err != nil {
			return errors.NewByError(err)
		}
		return nil
	}

	r.CreatedAt = time.Now()
	r.ID = primitive.NewObjectID()

	if err := db.GetDB().DefaultMongoConnection().InsertOne(ctx, agentGroupCollectionName, r); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func (r *AgentGroup) isDuplicate(ctx context.Context) bool {
	q := bson.M{"value": r.Value}

	if !r.ID.IsZero() {
		q["_id"] = bson.M{"$ne": r.ID}
	}

	count, err := db.GetDB().ReportMongoConnection().CountDocuments(ctx, agentGroupCollectionName, q)
	if err != nil {
		return true
	}

	return count > 0
}

func (rs *AgentGroups) List(ctx context.Context, search string, p *web.Pagination) error {
	q := bson.M{}
	if search != "" {
		q["value"] = bson.M{"$regex": search}
	}

	if err := db.GetDB().ReportMongoConnection().Find(ctx, q, agentGroupCollectionName, p, rs); err != nil {
		return errors.NewByError(err)
	}

	count, err := db.GetDB().ReportMongoConnection().CountDocuments(ctx, agentGroupCollectionName, q)
	if err != nil {
		return errors.NewByError(err)
	}
	p.TotalCount = count
	return nil
}

func (r *AgentGroup) Load(ctx context.Context) error {
	q := bson.M{"_id": r.ID}
	if err := db.GetDB().ReportMongoConnection().FindOne(ctx, q, agentGroupCollectionName, r); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func (r *AgentGroup) Remove(ctx context.Context) error {
	q := bson.M{"_id": r.ID}
	if err := db.GetDB().DefaultMongoConnection().DeleteMany(ctx, agentGroupCollectionName, q); err != nil {
		return errors.NewByError(err)
	}
	return nil
}
