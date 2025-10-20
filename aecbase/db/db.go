package db

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/web"
	"context"
	"reflect"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

func (conn *mongoConn) FindOne(ctx context.Context, q bson.M, collectionName string, resp interface{}, ops ...*options.FindOneOptions) error {
	// Find a single document
	err := conn.db.Collection(collectionName).FindOne(ctx, q, ops...).Decode(resp)
	if err != nil {
		return errors.NewByError(err)
	}
	return nil

}

// FindByLowMemory finds documents in the specified collection that match the given query and populates the response array with the decoded items.
// The query is specified as a bson.M object.
// The collectionName parameter specifies the name of the collection to search in.
// The resp parameter is a pointer to the response array where the decoded items will be appended.
// Returns an error if there was a problem executing the query or decoding the items.
func (conn *mongoConn) FindByLowMemory(ctx context.Context, q bson.M, collectionName string, pagination *web.Pagination, resp interface{}, op ...*options.FindOptions) error {
	myOp := options.Find()
	myOp.SetSort(bson.M{"_id": -1})

	if pagination != nil {
		myOp.SetLimit(int64(pagination.PageSize))
		myOp.SetSkip(int64(pagination.Offset))
		if pagination.Sort != "" {
			myOp.SetSort(buildSortDoc(pagination.Sort))
		}
	}
	opList := []*options.FindOptions{myOp}

	if len(op) > 0 {
		opList = append(opList, op...)
	}
	// Find documents
	cursor, err := conn.db.Collection(collectionName).Find(ctx, q, opList...)
	if err != nil {
		return errors.NewByError(err)
	}

	defer cursor.Close(ctx)
	for cursor.Next(ctx) {
		item := reflect.New(reflect.TypeOf(resp).Elem().Elem()).Interface()
		err := cursor.Decode(item)
		if err != nil {
			return errors.NewByError(err)
		}
		// Append the decoded item to the response array
		// resp = append(resp.([]interface{}), item)
		respVal := reflect.ValueOf(resp).Elem()
		itemVal := reflect.ValueOf(item).Elem()
		respVal.Set(reflect.Append(respVal, itemVal))
	}
	return nil
}

// Find executes a query on the specified collection and populates the provided response object with the results.
// It takes a query filter, the name of the collection, and a pointer to the response object as parameters.
// The query filter should be a bson.M object representing the query criteria.
// The response object should be a pointer to a variable that can hold the query results.
// If an error occurs during the query execution, it will be returned.
func (conn *mongoConn) Find(ctx context.Context, q bson.M, collectionName string, pagination *web.Pagination, resp interface{}, op ...*options.FindOptions) error {
	myOp := options.Find()
	myOp.SetSort(bson.M{"_id": -1})

	if pagination != nil {
		myOp.SetLimit(int64(pagination.PageSize))
		myOp.SetSkip(int64(pagination.Offset))
		if pagination.Sort != "" {
			myOp.SetSort(buildSortDoc(pagination.Sort))
		}
	}
	opList := []*options.FindOptions{myOp}

	if len(op) > 0 {
		opList = append(opList, op...)
	}

	// Find documents
	cursor, err := conn.db.Collection(collectionName).Find(ctx, q, opList...)
	if err != nil {
		return errors.NewByError(err)
	}
	defer cursor.Close(ctx)
	err = cursor.All(ctx, resp)
	if err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func (conn *mongoConn) InsertOne(ctx context.Context, collectionName string, doc interface{}) error {
	// Insert a single document
	_, err := conn.db.Collection(collectionName).InsertOne(ctx, doc)
	if err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func (conn *mongoConn) InsertMany(ctx context.Context, collectionName string, docs []interface{}) error {
	// Insert multiple documents
	_, err := conn.db.Collection(collectionName).InsertMany(ctx, docs)
	if err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func (conn *mongoConn) UpdateOne(ctx context.Context, collectionName string, filter bson.M, update bson.M, op ...*options.UpdateOptions) error {
	// Update a single document
	_, err := conn.db.Collection(collectionName).UpdateOne(ctx, filter, update, op...)
	if err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func (conn *mongoConn) UpdateMany(ctx context.Context, collectionName string, filter bson.M, update bson.M) error {
	// Update multiple documents
	_, err := conn.db.Collection(collectionName).UpdateMany(ctx, filter, update)
	if err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func (conn *mongoConn) DeleteOne(ctx context.Context, collectionName string, filter bson.M) error {
	// Delete a single document
	_, err := conn.db.Collection(collectionName).DeleteOne(ctx, filter)
	if err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func (conn *mongoConn) DeleteMany(ctx context.Context, collectionName string, filter bson.M) error {
	// Delete multiple documents
	_, err := conn.db.Collection(collectionName).DeleteMany(ctx, filter)
	if err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func (conn *mongoConn) CountDocuments(ctx context.Context, collectionName string, filter bson.M) (int64, error) {
	// Count documents
	count, err := conn.db.Collection(collectionName).CountDocuments(ctx, filter)
	if err != nil {
		return 0, errors.NewByError(err)
	}
	return count, nil
}

func (conn *mongoConn) Aggregate(ctx context.Context, collectionName string, pipeline interface{}, resp interface{}) error {
	// Run an aggregation pipeline
	cursor, err := conn.db.Collection(collectionName).Aggregate(ctx, pipeline)
	if err != nil {
		return errors.NewByError(err)
	}
	defer cursor.Close(ctx)
	err = cursor.All(ctx, resp)
	if err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func buildSortDoc(sort string) bson.M {
	if sort == "" {
		return nil
	}
	if strings.Contains(sort, "-") {
		return bson.M{strings.Replace(sort, "-", "", 1): -1}
	}
	return bson.M{sort: 1}
}

// CreateIndex :
func (conn *mongoConn) CreateIndex(ctx context.Context, collectionName string, indexes []mongo.IndexModel) error {
	// Create an index
	_, err := conn.db.Collection(collectionName).Indexes().CreateMany(ctx, indexes)
	if err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func (conn *mongoConn) DBName() string {
	return conn.db.Name()
}

func (conn *mongoConn) ClientOptions() *options.ClientOptions {
	return conn.options
}

// Ping :
func (conn *mongoConn) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()

	if err := conn.db.Client().Ping(ctx, readpref.Primary()); err != nil {
		return err
	}
	return nil
}

func (conn *mongoConn) BulkWrite(ctx context.Context, collectionName string, models []mongo.WriteModel, options ...*options.BulkWriteOptions) (*mongo.BulkWriteResult, error) {

	return conn.db.Collection(collectionName).BulkWrite(ctx, models, options...)
}
