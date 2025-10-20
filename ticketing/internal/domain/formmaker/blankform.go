package formmaker

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	blankFormCollection = "blankform"
)

// InsertBlankForm :
func InsertBlankForm(ctx context.Context, form map[string]interface{}) (map[string]interface{}, error) {
	form["code"] = fmt.Sprint(time.Now().UnixNano())
	//Marshal and unmarshal the recieved map string
	form["_id"] = primitive.NewObjectID()
	form["created_at"] = time.Now()
	if err := db.GetDB().DefaultMongoConnection().InsertOne(ctx, blankFormCollection, form); err != nil {
		return nil, errors.NewByError(err)
	}
	return form, nil

}

// UpdateBlankForm :
func UpdateBlankForm(ctx context.Context, form map[string]interface{}, id primitive.ObjectID) error {

	if err := db.GetDB().DefaultMongoConnection().UpdateOne(ctx, blankFormCollection, bson.M{"_id": id}, bson.M{"$set": &form}); err != nil {
		return errors.NewByError(err)
	}

	return nil

}

// RemoveBlankForm :
func RemoveBlankForm(ctx context.Context, id primitive.ObjectID) error {

	if err := db.GetDB().DefaultMongoConnection().DeleteOne(ctx, blankFormCollection, bson.M{"_id": id}); err != nil {
		return errors.NewByError(err)
	}

	return nil

}

// LoadBlankFormByID :
func LoadBlankFormByID(ctx context.Context, id primitive.ObjectID) (map[string]interface{}, error) {

	form := make(map[string]interface{})

	err := db.GetDB().DefaultMongoConnection().FindOne(ctx, bson.M{"_id": id}, blankFormCollection, &form)
	if err != nil {
		return nil, errors.NewByError(err)
	}

	return form, nil

}

// LoadBlankFormByCode :
func LoadBlankFormByCode(ctx context.Context, code string) (map[string]interface{}, error) {

	form := make(map[string]interface{})
	if err := db.GetDB().DefaultMongoConnection().FindOne(ctx, bson.M{"code": code}, blankFormCollection, &form); err != nil {
		return nil, errors.NewByError(err)

	}
	return form, nil
}

// LoadBlankForm :
func LoadBlankForm(ctx context.Context, codes []string, search string) ([]map[string]interface{}, error) {

	form := make([]map[string]interface{}, 0)
	q := bson.M{}

	if len(codes) > 0 {
		q["code"] = bson.M{"$in": codes}
	}

	if search != "" {
		q["form_type"] = bson.M{"$regex": search}
	}
	if err := db.GetDB().DefaultMongoConnection().Find(ctx, q, blankFormCollection, nil, &form); err != nil {
		return nil, errors.NewByError(err)
	}
	return form, nil

}
