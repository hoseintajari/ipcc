package user

import (
	"company/ipcc/aecbase/db"
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestIsEmailOrMobileNumberDuplicate(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	defer mt.ClearCollections()

	mt.Run("success duplicate email", func(mt *mtest.T) {

		mt.Coll = mt.CreateCollection(mtest.Collection{Name: userCollectionName}, false)
		db.GetDB().MockDB(mt.DB)

		mt.AddMockResponses(mtest.CreateCursorResponse(1, "test.users", mtest.FirstBatch, bson.D{{"n", 1}}))

		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		defer cancel()
		want := true
		got := isEmailOrMobileNumberDuplicate(ctx, "k.khodayari@ravanertenat.com", "", primitive.NewObjectID())
		if want != got {
			t.Fatalf("want %v got %v", want, got)
		}
	})
	mt.Run("success duplicate mobile", func(mt *mtest.T) {

		mt.Coll = mt.CreateCollection(mtest.Collection{Name: userCollectionName}, false)
		db.GetDB().MockDB(mt.DB)

		mt.AddMockResponses(mtest.CreateCursorResponse(1, "test.users", mtest.FirstBatch, bson.D{{"n", 1}}))

		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		defer cancel()
		want := true
		got := isEmailOrMobileNumberDuplicate(ctx, "", "09190070450", primitive.NewObjectID())
		if want != got {
			t.Fatalf("want %v got %v", want, got)
		}
	})

	mt.Run("success duplicate mobile", func(mt *mtest.T) {

		mt.Coll = mt.CreateCollection(mtest.Collection{Name: userCollectionName}, false)
		db.GetDB().MockDB(mt.DB)

		mt.AddMockResponses(mtest.CreateCursorResponse(1, "test.users", mtest.FirstBatch, bson.D{{"n", 0}}))

		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		defer cancel()
		want := false
		got := isEmailOrMobileNumberDuplicate(ctx, "k.khodayari@ravanertenat.com", "", primitive.NewObjectID())
		if want != got {
			t.Fatalf("want %v got %v", want, got)
		}
	})

	mt.Run("success duplicate mobile", func(mt *mtest.T) {

		mt.Coll = mt.CreateCollection(mtest.Collection{Name: userCollectionName}, false)
		db.GetDB().MockDB(mt.DB)

		mt.AddMockResponses(mtest.CreateCursorResponse(1, "test.users", mtest.FirstBatch, bson.D{{"n", 0}}))

		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		defer cancel()
		want := false
		got := isEmailOrMobileNumberDuplicate(ctx, "", "09190070450", primitive.NewObjectID())
		if want != got {
			t.Fatalf("want %v got %v", want, got)
		}
	})

}

func TestCreate(t *testing.T) {

	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	defer mt.ClearCollections()

	mt.Run("success create user", func(mt *mtest.T) {

		mt.Coll = mt.CreateCollection(mtest.Collection{Name: userCollectionName}, false)
		db.GetDB().MockDB(mt.DB)
		mt.AddMockResponses(mtest.CreateCursorResponse(1, "test.users", mtest.FirstBatch, bson.D{{"n", 0}}))

		mt.AddMockResponses(mtest.CreateSuccessResponse())

		userData := User{
			Email:        "k.khodayari@ravanertebat.com",
			MobileNumber: "09190070450",
			Password:     "123456",
			FullName:     "Kamyab Khodayari",
			CreatedAt:    time.Now(),
			IsAdmin:      true,
			// ExtensionUUID:        uuid.New().String(),
			IsScreenRecordEnable: true,
			SupervisorFullName:   "Ali",
			SupervisorUserID:     primitive.NewObjectID(),
			// AgentUUID:            uuid.New().String(),
			AgentGroupID: primitive.NewObjectID().Hex(),
			AgentGroup:   "AgentGroup",
		}
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		defer cancel()
		idStr, err := userData.Create(ctx)
		if err != nil {
			t.Fatalf("error create user : %v", err)
		}
		id, err := primitive.ObjectIDFromHex(idStr)
		if err != nil {
			t.Fatalf("error covert user id : %v", err)
		}
		userData.ID = id
		userDataBson, err := bson.Marshal(userData)
		if err != nil {
			t.Fatalf("error marshal user data : %v", err)
		}
		var userDataDoc bson.D
		err = bson.Unmarshal(userDataBson, &userDataDoc)
		if err != nil {
			t.Fatalf("error unmarshal user data : %v", err)
		}
		mt.ClearMockResponses()
		mt.AddMockResponses(mtest.CreateCursorResponse(1, "test.user", mtest.FirstBatch, userDataDoc))
		v := new(User)

		err = v.FindByID(context.Background(), userData.ID)
		if err != nil {
			t.Fatalf("error find user by id : %v", err)
		}
		assert.Equal(t, userData.Email, v.Email)
	})

	mt.Run("error create user", func(mt *mtest.T) {
		mt.ClearMockResponses()
		mt.Coll = mt.CreateCollection(mtest.Collection{Name: userCollectionName}, false)
		db.GetDB().MockDB(mt.DB)
		mt.AddMockResponses(mtest.CreateCursorResponse(1, "test.users", mtest.FirstBatch, bson.D{{"n", 0}}))

		//error
		mt.AddMockResponses(mtest.CreateCommandErrorResponse(mtest.CommandError{
			Code:    11000, // Example error code
			Message: "simulated error",
		}))
		userData := User{
			Email:        "k.khodayari@ravanertebat.com",
			MobileNumber: "09190070450",
			Password:     "123456",
			FullName:     "Kamyab Khodayari",
			CreatedAt:    time.Now(),
			IsAdmin:      true,
			// ExtensionUUID:        uuid.New().String(),
			IsScreenRecordEnable: true,
			SupervisorFullName:   "Ali",
			SupervisorUserID:     primitive.NewObjectID(),
			// AgentUUID:            uuid.New().String(),
			AgentGroupID: primitive.NewObjectID().Hex(),
			AgentGroup:   "AgentGroup",
		}
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		defer cancel()
		_, err := userData.Create(ctx)
		if err == nil {
			t.Fatalf("wrong nil error ")
		}

	})
}

func TestIsExtensionDuplicate(t *testing.T) {

	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	defer mt.ClearCollections()

	mt.Run("success duplicate extension", func(mt *mtest.T) {

		mt.Coll = mt.CreateCollection(mtest.Collection{Name: userCollectionName}, false)
		db.GetDB().MockDB(mt.DB)

		mt.AddMockResponses(mtest.CreateCursorResponse(1, "test.users", mtest.FirstBatch, bson.D{{"n", 1}}))

		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		defer cancel()
		want := true
		got := isExtensionDuplicate(ctx, primitive.NewObjectID(), "100")
		if want != got {
			t.Fatalf("want %v got %v", want, got)
		}
	})

	mt.Run("success not duplicate extension", func(mt *mtest.T) {

		mt.Coll = mt.CreateCollection(mtest.Collection{Name: userCollectionName}, false)
		db.GetDB().MockDB(mt.DB)

		mt.AddMockResponses(mtest.CreateCursorResponse(1, "test.users", mtest.FirstBatch, bson.D{{"n", 0}}))

		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		defer cancel()
		want := false
		got := isExtensionDuplicate(ctx, primitive.NewObjectID(), "100")
		if want != got {
			t.Fatalf("want %v got %v", want, got)
		}
	})
}

func TestUpdateUser(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	defer mt.ClearCollections()

	mt.Run("success update user", func(mt *mtest.T) {

		mt.Coll = mt.CreateCollection(mtest.Collection{Name: userCollectionName}, false)
		db.GetDB().MockDB(mt.DB)

		userData := User{
			Email:        "k.khodayari@ravanertebat.com",
			MobileNumber: "09190070450",
			Password:     "123456",
			FullName:     "Kamyab Khodayari",
			CreatedAt:    time.Now(),
			IsAdmin:      true,
			// ExtensionUUID:        uuid.New().String(),
			IsScreenRecordEnable: true,
			SupervisorFullName:   "Ali",
			SupervisorUserID:     primitive.NewObjectID(),
			// AgentUUID:            uuid.New().String(),
			AgentGroupID: primitive.NewObjectID().Hex(),
			AgentGroup:   "AgentGroup",
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		userData.ID = primitive.NewObjectID()
		userDataBson, err := bson.Marshal(userData)
		if err != nil {
			t.Fatalf("error marshal user data : %v", err)
		}
		var userDataDoc bson.D
		err = bson.Unmarshal(userDataBson, &userDataDoc)
		if err != nil {
			t.Fatalf("error unmarshal user data : %v", err)
		}
		mt.AddMockResponses(mtest.CreateCursorResponse(1, "test.users", mtest.FirstBatch, bson.D{{"n", 0}}))
		mt.AddMockResponses(mtest.CreateCursorResponse(1, "test.users", mtest.FirstBatch, bson.D{{"n", 0}}))
		mt.AddMockResponses(mtest.CreateCursorResponse(1, "test.user", mtest.FirstBatch, userDataDoc))
		mt.AddMockResponses(mtest.CreateSuccessResponse())

		userData.Email = "k.khodayari12@ravanertebat.com"
		userData.FullName = "Kamyab Khodayari12"
		userData.SupervisorFullName = "Ali12"

		if err := userData.UpdateUser(ctx); err != nil {
			t.Fatalf("error update user : %v", err)
		}
		userDataBson, err = bson.Marshal(userData)
		if err != nil {
			t.Fatalf("error marshal user data : %v", err)
		}
		err = bson.Unmarshal(userDataBson, &userDataDoc)
		if err != nil {
			t.Fatalf("error unmarshal user data : %v", err)
		}
		mt.AddMockResponses(mtest.CreateCursorResponse(1, "test.user", mtest.FirstBatch, userDataDoc))

		v := new(User)

		err = v.FindByID(context.Background(), userData.ID)
		if err != nil {
			t.Fatalf("error find user by id : %v", err)
		}
		assert.Equal(t, userData.Email, v.Email)
		assert.Equal(t, userData.FullName, v.FullName)
		assert.Equal(t, userData.SupervisorFullName, v.SupervisorFullName)

	})
}
