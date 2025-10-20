package flowform

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/log"
	"company/ipcc/ticketing/internal/domain/formmaker"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var (
	flowFormCollectionName = "flow_form"
)

type (
	//FlowForm flow form struct
	FlowForm struct {
		ID        primitive.ObjectID `bson:"_id"`
		IssueType string             `bson:"issueTypeId" `
		Status    string             `bson:"status" `
		StatusID  string             `bson:"statusId"`
		Forms     []Form             `bson:"forms"  `
	}
	//FlowForms flow form slice struct
	FlowForms []FlowForm
)

// Form :
type Form struct {
	Code string `bson:"code" json:"code"`
	Name string `bson:"name" json:"name"`
}

// Save : save flow form
func (f *FlowForm) Save(ctx context.Context) error {

	f.ID = primitive.NewObjectID()

	if err := db.GetDB().DefaultMongoConnection().InsertOne(ctx, flowFormCollectionName, f); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

// Update update flow form
func (f *FlowForm) Update(ctx context.Context) error {
	if err := db.GetDB().DefaultMongoConnection().UpdateOne(ctx, flowFormCollectionName, bson.M{"_id": f.ID}, bson.M{"$set": f}); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

// LoadForm load flow form by id
func (f *FlowForm) LoadForm(ctx context.Context, id primitive.ObjectID) error {
	if err := db.GetDB().DefaultMongoConnection().FindOne(ctx, bson.M{"_id": id}, flowFormCollectionName, f); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

// LoadFormByCode load blank form by code
func (f FlowForm) LoadFormByCode(ctx context.Context, code string) error {
	q := bson.M{"forms.code": code}
	if err := db.GetDB().DefaultMongoConnection().FindOne(ctx, q, flowFormCollectionName, &f); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

// RemoveForm remove flow form by id
func RemoveForm(ctx context.Context, id primitive.ObjectID) error {
	if err := db.GetDB().DefaultMongoConnection().DeleteOne(ctx, flowFormCollectionName, bson.M{"_id": id}); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

// LoadFormByStatus load flow form by status and issue type
func (fs *FlowForms) LoadFormByStatus(ctx context.Context, statusID, issueTypeID string) error {
	q := bson.M{"issueTypeId": issueTypeID}
	if statusID != "" {
		q["statusId"] = statusID
	}

	if err := db.GetDB().DefaultMongoConnection().Find(ctx, q, flowFormCollectionName, nil, fs); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

// CheckRequiredForm check needs form for do transition or not
func (fs *FlowForms) CheckRequiredForm(ctx context.Context, issueType, statusID, ticketKey string) bool {
	q := bson.M{"issueTypeId": issueType, "statusId": statusID}

	err := db.GetDB().DefaultMongoConnection().Find(ctx, q, flowFormCollectionName, nil, fs)

	if err != nil {
		ctx = log.SetStatusCodeToLoggerContext(ctx, 500)
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		ctx = log.SetRequestBodyToLoggerContext(ctx, q)
		log.Error(ctx, "error get flow form by issue type and status")
		return false
	}

	if len(*fs) < 1 {
		return false
	}
	codes := []string{}
	count := 0
	for _, form := range *fs {
		for _, id := range form.Forms {
			count++
			codes = append(codes, id.Code)
		}
	}
	project := bson.M{"_id": 1}
	result, err := formmaker.LoadFormResultByStatus(ctx, statusID, ticketKey, codes, project)
	if err != nil {
		ctx = log.SetStatusCodeToLoggerContext(ctx, 500)
		ctx = log.SetResponseBodyToLoggerContext(ctx, err.Error())
		ctx = log.SetRequestBodyToLoggerContext(ctx, q)
		log.Error(ctx, "error get form result by issue type and status")
		return false
	}

	if len(result) == count {
		return false
	}

	return true

}

// RequiredForm return array of form id required in this status of ticket
// need optimize for list of ticket
func RequiredForm(ctx context.Context, issueType, statusID, ticketKey string) []map[string]interface{} {

	q := bson.M{"issueTypeId": issueType, "statusId": statusID}
	forms := new(FlowForms)
	if err := db.GetDB().DefaultMongoConnection().Find(ctx, q, flowFormCollectionName, nil, forms); err != nil {
		return nil
	}

	if len(*forms) < 1 {
		return nil
	}

	ids := []string{}
	for _, form := range *forms {
		for _, id := range form.Forms {
			ids = append(ids, id.Code)
		}
	}

	project := bson.M{"map.code": 1}

	result, err := formmaker.LoadFormResultByStatus(ctx, statusID, ticketKey, ids, project)

	if err != nil {
		return nil
	}

	var resp []map[string]interface{}
	for _, form := range *forms {
		for _, id := range form.Forms {
			if !isExist(id.Code, result) {
				resp = append(resp, map[string]interface{}{"code": id.Code, "name": id.Name})
			}
		}
	}
	return resp

}

func isExist(id string, results []map[string]interface{}) bool {
	for _, result := range results {
		tmp, _ := result["map"].(map[string]interface{})

		if tmp["code"] == id {

			return true
		}
	}

	return false
}

// LoadTicketFormCount load ticket form count by q
func LoadTicketFormCount(ctx context.Context, id primitive.ObjectID, statusID, issueTypeID string, codes []Form) (int64, error) {
	q := bson.M{"statusId": statusID, "issueTypeId": issueTypeID}

	queries := []bson.M{}

	for _, id := range codes {
		queries = append(queries, bson.M{"forms.code": id.Code})
	}

	if len(queries) > 0 {
		q["$or"] = queries
	}
	if !id.IsZero() {
		q["_id"] = bson.M{"$ne": id}
	}

	count, err := db.GetDB().DefaultMongoConnection().CountDocuments(ctx, flowFormCollectionName, q)
	if err != nil {
		return 0, errors.NewByError(err)
	}

	return count, nil

}
