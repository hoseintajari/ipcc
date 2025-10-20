package extension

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
	reasonCollection = "reasons"
)

type Reason struct {
	ID        primitive.ObjectID `bson:"_id"`
	Type      string
	Value     string
	CreatedAt time.Time `bson:"createdAt,omitempty"`
}

type Reasons []Reason

func (r *Reason) Upsert(ctx context.Context) error {

	if r.isDuplicate(ctx) {
		return errors.New(errors.DuplicateReason)
	}

	if !r.ID.IsZero() {
		return db.GetDB().DefaultMongoConnection().UpdateOne(ctx, reasonCollection, bson.M{"_id": r.ID}, bson.M{"$set": r})
	}

	r.CreatedAt = time.Now()
	r.ID = primitive.NewObjectID()

	return db.GetDB().DefaultMongoConnection().InsertOne(ctx, reasonCollection, r)

}

func (r *Reason) isDuplicate(ctx context.Context) bool {
	q := bson.M{"value": r.Value, "type": r.Type}

	if !r.ID.IsZero() {
		q["_id"] = bson.M{"$ne": r.ID}
	}

	count, err := db.GetDB().ReportMongoConnection().CountDocuments(ctx, reasonCollection, q)
	if err != nil {
		return true
	}

	return count > 0
}

func (rs *Reasons) List(ctx context.Context, search, tYpe string, p *web.Pagination) error {
	q := bson.M{}
	if search != "" {
		q["value"] = bson.M{"$regex": search}
	}
	if tYpe != "" {
		q["type"] = tYpe

	}

	if err := db.GetDB().ReportMongoConnection().Find(ctx, q, reasonCollection, p, rs); err != nil {
		return err
	}

	count, err := db.GetDB().ReportMongoConnection().CountDocuments(ctx, reasonCollection, q)
	p.TotalCount = count
	return err
}

func (r *Reason) Load(ctx context.Context) error {
	q := bson.M{"_id": r.ID}
	return db.GetDB().ReportMongoConnection().FindOne(ctx, q, reasonCollection, r)
}

func (r *Reason) Remove(ctx context.Context) error {
	q := bson.M{"_id": r.ID}
	return db.GetDB().DefaultMongoConnection().DeleteMany(ctx, reasonCollection, q)
}
