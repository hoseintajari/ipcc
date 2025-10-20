package subject

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/shared"
	"context"
	"sort"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	subjectCollectionName = "subject"
)

// Subject used in L1,L2,L3
type Subject struct {
	Title       string
	Description string
	Icon        string
	Attachment  Attachment
	Code        string
}

// L1 subject level 1 struct
type L1 struct {
	ID        primitive.ObjectID `bson:"_id"`
	RolesCode []string           `bson:"rolesCode"`
	Type      string
	Priority  int
	Subject
	Children L2Slice
}

// Attachment attachment struct
type Attachment struct {
	Description string   `json:"description"`
	Files       []string `json:"files"`
}

// L1Slice array of l1 subject
type L1Slice []L1

// L2 subject level 2 struct
type L2 struct {
	ID primitive.ObjectID `bson:"_id"`
	Subject
	IssueTypeID     string
	Children        L3Slice
	AgentRoleCode   string   `bson:"agentRoleCode"`
	RolesCode       []string `bson:"rolesCode"`
	Priority        int
	ActionGroups    []string `bson:"actionGroup"`
	IsGeneralTicket bool     `bson:"isGeneralTicket"`
}

// L2Slice array of l2 subject
type L2Slice []L2

// L3 subject level 3 struct
type L3 struct {
	ID primitive.ObjectID `bson:"_id"`
	Subject
	Priority int
}

// L3Slice array of l3 subject
type L3Slice []L3

// Save subject L1
func (v *L1) Save(ctx context.Context) error {
	if v.Code == "" {
		for {
			code := shared.GenerateCode()
			v.Code = code

			if !findByCode(ctx, code) {
				break
			}
		}
	}

	if !v.ID.IsZero() {
		if err := db.GetDB().DefaultMongoConnection().UpdateOne(ctx, subjectCollectionName, bson.M{"_id": v.ID}, bson.M{"$set": v}); err != nil {
			return errors.NewByError(err)
		}
		return nil
	}

	v.ID = primitive.NewObjectID()

	if err := db.GetDB().DefaultMongoConnection().InsertOne(ctx, subjectCollectionName, v); err != nil {
		return errors.NewByError(err)
	}
	return nil

}

func findByCode(ctx context.Context, code string) bool {
	queries := []bson.M{{"subject.code": code}, {"subject.children.code": code}, {"subject.children.children.code": code}}

	count, err := db.GetDB().DefaultMongoConnection().CountDocuments(ctx, subjectCollectionName, bson.M{"$or": queries})
	if err != nil || count > 0 {
		return true
	}
	return false
}

// LoadByID load subject level 1 using id
func (v *L1) LoadByID(ctx context.Context, id primitive.ObjectID) error {
	if err := db.GetDB().DefaultMongoConnection().FindOne(ctx, bson.M{"_id": id}, subjectCollectionName, v); err != nil {
		return errors.NewByError(err)
	}
	return nil

}

// DeleteL1 subject L1
func DeleteL1(ctx context.Context, id primitive.ObjectID) error {
	if err := db.GetDB().DefaultMongoConnection().DeleteOne(ctx, subjectCollectionName, bson.M{"_id": id}); err != nil {
		return errors.NewByError(err)
	}

	return nil
}

// Save subject L2
func (v *L2) Save(ctx context.Context, L1ID primitive.ObjectID) error {
	parent := new(L1)
	if err := parent.LoadByID(ctx, L1ID); err != nil {
		return errors.NewByError(err)
	}
	if v.Code == "" {
		for {
			code := shared.GenerateCode()
			v.Code = code

			if !findByCode(ctx, code) {
				break
			}
		}
	}

	if !v.ID.IsZero() {
		index := sort.Search(len(parent.Children), func(i int) bool { return v.ID.Hex() <= parent.Children[i].ID.Hex() })
		if index >= 0 {
			parent.Children[index] = *v
		} else {
			v.ID = primitive.NewObjectID()
			parent.Children = append(parent.Children, *v)
		}
	} else {
		v.ID = primitive.NewObjectID()
		parent.Children = append(parent.Children, *v)
	}
	if err := db.GetDB().DefaultMongoConnection().UpdateOne(ctx, subjectCollectionName, bson.M{"_id": parent.ID}, bson.M{"$set": parent}); err != nil {
		return errors.NewByError(err)
	}

	return nil

}

// LoadByID L2
func (v *L2) LoadByID(ctx context.Context, parent, id primitive.ObjectID) error {
	l1 := new(L1)
	if err := l1.LoadByID(ctx, parent); err != nil {
		return errors.NewByError(err)
	}
	index := sort.Search(len(l1.Children), func(i int) bool { return id.Hex() <= l1.Children[i].ID.Hex() })
	if index < 0 || len(l1.Children) <= 0 {
		return errors.New(errors.SubjectNotFound)
	}
	*v = l1.Children[index]
	return nil
}

// DeleteL2 subject L2
func DeleteL2(ctx context.Context, parent, id primitive.ObjectID) error {
	l1 := new(L1)
	if err := l1.LoadByID(ctx, parent); err != nil {
		return errors.NewByError(err)
	}
	index := sort.Search(len(l1.Children), func(i int) bool { return id.Hex() <= l1.Children[i].ID.Hex() })
	if index < 0 || len(l1.Children) <= 0 {
		return errors.New(errors.SubjectNotFound)
	}
	l1.Children = append(l1.Children[:index], l1.Children[index+1:]...)

	if err := l1.Save(ctx); err != nil {
		return errors.NewByError(err)
	}

	return nil
}

// Save subject L3
func (v *L3) Save(ctx context.Context, L1ID, L2ID primitive.ObjectID) error {
	parent := new(L1)
	if err := parent.LoadByID(ctx, L1ID); err != nil {
		return errors.NewByError(err)
	}
	index := sort.Search(len(parent.Children), func(i int) bool { return L2ID.Hex() <= parent.Children[i].ID.Hex() })
	if index < 0 || len(parent.Children) <= 0 {
		return errors.New("L2 not found")
	}

	if v.Code == "" {
		for {
			code := shared.GenerateCode()
			v.Code = code

			if !findByCode(ctx, code) {
				break
			}
		}
	}

	if !v.ID.IsZero() {
		l3Index := sort.Search(len(parent.Children[index].Children), func(i int) bool { return v.ID.Hex() <= parent.Children[index].Children[i].ID.Hex() })
		if l3Index >= 0 {
			parent.Children[index].Children[l3Index] = *v
		} else {
			v.ID = primitive.NewObjectID()
			parent.Children[index].Children = append(parent.Children[index].Children, *v)
		}
	} else {
		v.ID = primitive.NewObjectID()
		parent.Children[index].Children = append(parent.Children[index].Children, *v)
	}

	if err := db.GetDB().DefaultMongoConnection().UpdateOne(ctx, subjectCollectionName, bson.M{"_id": parent.ID}, bson.M{"$set": parent}); err != nil {
		return errors.NewByError(err)
	}

	return nil

}

// LoadByID L3
func (v *L3) LoadByID(ctx context.Context, parentl1, parentl2, id primitive.ObjectID) error {
	l2 := new(L2)
	if err := l2.LoadByID(ctx, parentl1, parentl2); err != nil {
		return errors.NewByError(err)
	}
	index := sort.Search(len(l2.Children), func(i int) bool { return id.Hex() <= l2.Children[i].ID.Hex() })
	if index < 0 || len(l2.Children) <= 0 {
		return errors.New(errors.SubjectNotFound)
	}
	*v = l2.Children[index]
	return nil
}

// DeleteL3 subject L3
func DeleteL3(ctx context.Context, parentl1, parentl2, id primitive.ObjectID) error {
	l2 := new(L2)
	if err := l2.LoadByID(ctx, parentl1, parentl2); err != nil {
		return errors.NewByError(err)
	}
	index := sort.Search(len(l2.Children), func(i int) bool { return id.Hex() <= l2.Children[i].ID.Hex() })
	if index < 0 {
		return errors.New(errors.SubjectNotFound)
	}
	if l2.Children[index].ID.Hex() != id.Hex() {
		return errors.New(errors.SubjectNotFound)
	}
	l2.Children = append(l2.Children[:index], l2.Children[index+1:]...)

	if err := l2.Save(ctx, parentl1); err != nil {
		return errors.NewByError(err)

	}
	return nil
}

// LoadAll subjects
func (v *L1Slice) LoadAll(ctx context.Context, typ string) error {
	q := bson.M{}
	if typ != "" {
		q["type"] = typ
	}

	if err := db.GetDB().DefaultMongoConnection().Find(ctx, q, subjectCollectionName, nil, v); err != nil {
		return errors.NewByError(err)
	}
	return nil

}

// LoadSpecialSubject load subject and level2,3 child
func LoadSpecialSubject(ctx context.Context, l1ID, l2ID, l3ID string) (L1, error) {
	q := bson.M{}
	if l1ID == "" || l2ID == "" {
		return L1{}, errors.New(errors.IdRequired)
	}

	l1BsonID, err := primitive.ObjectIDFromHex(l1ID)
	if err != nil {
		return L1{}, errors.New("id of subject l1 is wrong")

	}
	l2BsonID, err := primitive.ObjectIDFromHex(l2ID)
	if err != nil {
		return L1{}, errors.New("id of subject l2 is wrong")

	}

	q["_id"] = l1BsonID

	q["children._id"] = l2BsonID

	if l3ID != "" {
		l3BsonID, err := primitive.ObjectIDFromHex(l3ID)
		if err != nil {
			return L1{}, errors.New("id of subject l3 is wrong")

		}

		q["children.children._id"] = l3BsonID

	}

	level1 := new(L1)

	err = db.GetDB().DefaultMongoConnection().FindOne(ctx, q, subjectCollectionName, level1)

	if err != nil {
		return *level1, errors.NewByError(err)
	}

	resp := new(L1)
	resp.ID = level1.ID
	resp.Priority = level1.Priority
	resp.Subject = level1.Subject
	resp.Type = level1.Type
	resp.Attachment = level1.Attachment
	resp.Icon = level1.Icon

	for _, child := range level1.Children {
		if child.ID.Hex() == l2ID {
			tmp := new(L2)
			tmp.ID = child.ID
			tmp.Subject = child.Subject
			tmp.IssueTypeID = child.IssueTypeID
			tmp.AgentRoleCode = child.AgentRoleCode
			tmp.RolesCode = child.RolesCode
			tmp.Priority = child.Priority
			tmp.ActionGroups = child.ActionGroups
			tmp.Attachment = child.Attachment
			tmp.ActionGroups = child.ActionGroups
			tmp.IsGeneralTicket = child.IsGeneralTicket
			tmp.Icon = child.Icon
			if l3ID == "" {
				tmp.Children = child.Children
			} else {
				for _, ch := range child.Children {
					if ch.ID.Hex() == l3ID {
						tmp3 := new(L3)
						tmp3.ID = ch.ID
						tmp3.Subject = ch.Subject
						tmp3.Priority = ch.Priority
						tmp3.Attachment = ch.Attachment
						tmp3.Icon = ch.Icon
						tmp.Children = append(tmp.Children, *tmp3)

					}
				}
			}
			resp.Children = append(resp.Children, *tmp)
			return *resp, nil
		}
	}

	return *resp, errors.New(errors.SubjectNotFound)

}

// LoadByCode load subject and level2,3 child
func LoadByCode(ctx context.Context, l1Code, l2Code, l3Code string) (L1, error) {
	q := bson.M{}
	if l1Code == "" || l2Code == "" {
		return L1{}, errors.New("empty code")
	}

	q["subject.code"] = l1Code

	q["children.subject.code"] = (l2Code)

	if l3Code != "" {

		q["children.children.subject.code"] = (l3Code)

	}

	level1 := new(L1)

	err := db.GetDB().DefaultMongoConnection().FindOne(ctx, q, subjectCollectionName, level1)

	if err != nil {
		return *level1, errors.NewByError(err)
	}

	resp := new(L1)
	resp.ID = level1.ID
	resp.Priority = level1.Priority
	resp.Subject = level1.Subject
	resp.Type = level1.Type
	resp.Attachment = level1.Attachment
	resp.Icon = level1.Icon
	resp.Code = level1.Code

	for _, child := range level1.Children {
		if child.Code == l2Code {
			tmp := new(L2)
			tmp.ID = child.ID
			tmp.Subject = child.Subject
			tmp.IssueTypeID = child.IssueTypeID
			tmp.AgentRoleCode = child.AgentRoleCode
			tmp.RolesCode = child.RolesCode
			tmp.Priority = child.Priority
			tmp.ActionGroups = child.ActionGroups
			tmp.Attachment = child.Attachment
			tmp.Icon = child.Icon
			tmp.Code = child.Code
			if l3Code == "" {
				tmp.Children = child.Children
			} else {
				for _, ch := range child.Children {
					if ch.Code == l3Code {
						tmp3 := new(L3)
						tmp3.ID = ch.ID
						tmp3.Subject = ch.Subject
						tmp3.Priority = ch.Priority
						tmp3.Attachment = ch.Attachment
						tmp3.Icon = ch.Icon
						tmp3.Code = ch.Code
						tmp.Children = append(tmp.Children, *tmp3)

					}
				}
			}
			resp.Children = append(resp.Children, *tmp)
			return *resp, nil
		}
	}

	return *resp, errors.New(errors.SubjectNotFound)

}

// GetIssueTypes get issue type by subject level 2 id
func GetIssueTypes(ctx context.Context, subjectLevel2IDs []primitive.ObjectID) (map[string]string, error) {
	q := bson.M{"children._id": bson.M{"$in": subjectLevel2IDs}}
	resp := new(L1Slice)
	op := options.Find().SetProjection(bson.M{"children.issuetypeid": 1, "children._id": 1})
	if err := db.GetDB().DefaultMongoConnection().Find(ctx, q, subjectCollectionName, nil, resp, op); err != nil {
		return nil, errors.NewByError(err)
	}

	issueMap := make(map[string]string)
	for _, l1 := range *resp {
		for _, l2 := range l1.Children {
			issueMap[l2.ID.Hex()] = l2.IssueTypeID
		}
	}

	return issueMap, nil

}
