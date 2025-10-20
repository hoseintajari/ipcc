package uploader

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/log"
	"company/ipcc/aecbase/web"
	"context"
	"path/filepath"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// Uploader :
type Uploader struct {
	CollectionName    string
	UploadPath        string
	MaxUploadFileSize int
	maxUploadFileSize int64
	UploadFileFormat  []string
}

var (
	uploader Uploader
)

// File :
type File struct {
	ID           primitive.ObjectID `bson:"_id,omitempty"`
	Name         string             `bson:"name"`
	OriginalName string             `bson:"originalName"`
	Path         string             `bson:"path"`
	Format       string             `bson:"format"`
	CheckSum     string             `bson:"checkSum"`
	CreatedAt    time.Time          `bson:"createdAt"`
	IsDeleted    bool               `bson:"isDeleted"`
}

// InitUploader :
func InitUploader(conf Uploader) {
	conf.maxUploadFileSize = int64(conf.MaxUploadFileSize) * 1000
	uploader = conf
	initIndexes()
}

func initIndexes() {
	t := time.Now()
	indexes := []mongo.IndexModel{
		{
			Keys: bson.M{"isDeleted": 1},
		},
		{
			Keys: bson.M{"checkSum": 1},
		},
		{
			Keys: bson.M{"path": 1},
		},
	}
	if err := db.GetDB().DefaultMongoConnection().CreateIndex(context.Background(), uploader.CollectionName, indexes); err != nil {
		ctx := log.NewContextWithValue(context.Background(), indexes, "error create index for files ", "", 500, "", "", log.GetTypeValueRepo(), "", "backend", "", "", t)
		log.Error(ctx, err.Error())
	}
}

func (f *File) ext() string {
	return filepath.Ext(f.Name)
}

func (f *File) nameNoExt() string {
	return strings.Replace(f.Name, f.ext(), "", -1)
}

func (f *File) original() string {
	return filepath.Join(uploader.UploadPath, f.Name)
}

// Rest :
func (f *File) Rest() map[string]interface{} {
	return map[string]interface{}{
		"id":           f.ID,
		"path":         f.Path,
		"originalName": f.OriginalName,
		"fileName":     f.Name,
	}
}

func (f *File) save(ctx context.Context) error {

	if !f.ID.IsZero() {
		return db.GetDB().DefaultMongoConnection().UpdateOne(ctx, uploader.CollectionName, bson.M{"_id": f.ID}, bson.M{"$set": f})
	}

	duplicate := new(File)
	if err := duplicate.load(ctx, f.CheckSum); err == nil {
		f = duplicate
		f.IsDeleted = false
		return db.GetDB().DefaultMongoConnection().UpdateOne(ctx, uploader.CollectionName, bson.M{"_id": f.ID}, bson.M{"$set": f})

	}
	f.CreatedAt = time.Now()

	return db.GetDB().DefaultMongoConnection().InsertOne(ctx, uploader.CollectionName, f)

}

// Delete remove file from db and set isDeleted to true in f
func (f *File) Delete(ctx context.Context) error {
	f.IsDeleted = true
	return db.GetDB().DefaultMongoConnection().UpdateOne(ctx, uploader.CollectionName, bson.M{"_id": f.ID}, bson.M{"$set": f})

}

// LoadByID :
func (f *File) LoadByID(ctx context.Context, id primitive.ObjectID) error {

	q := bson.M{"_id": id}
	return db.GetDB().DefaultMongoConnection().FindOne(ctx, q, uploader.CollectionName, f)

}

func (f *File) load(ctx context.Context, checksum string) error {

	q := bson.M{"checkSum": checksum}
	return db.GetDB().DefaultMongoConnection().FindOne(ctx, q, uploader.CollectionName, f)
}

func (f *File) loadByCheckSum(ctx context.Context, checksum string) error {

	q := bson.M{"checkSum": checksum, "isDeleted": false}
	return db.GetDB().DefaultMongoConnection().FindOne(ctx, q, uploader.CollectionName, f)
}

// LoadByPath :
func (f *File) LoadByPath(ctx context.Context, path string) error {
	q := bson.M{"path": path}
	return db.GetDB().DefaultMongoConnection().FindOne(ctx, q, uploader.CollectionName, f)
}

func (f *File) loadByName(ctx context.Context, name string) error {
	q := bson.M{
		"name": name,
	}
	return db.GetDB().DefaultMongoConnection().FindOne(ctx, q, uploader.CollectionName, f)
}

// CountFiles :
func CountFiles(ctx context.Context) int64 {
	query := bson.M{
		"isDeleted": false,
	}
	count, _ := db.GetDB().DefaultMongoConnection().CountDocuments(ctx, uploader.CollectionName, query)
	return count
}

// LoadFiles :
func LoadFiles(ctx context.Context, p *web.Pagination, format string) (files []File) {
	query := bson.M{
		"isDeleted": false,
	}

	if format != "" {
		query["format"] = format
	}

	err := db.GetDB().DefaultMongoConnection().Find(ctx, query, uploader.CollectionName, p, &files)

	if err != nil {
		return nil
	}

	return files
}

// LoadFilesForServe :
func LoadFilesForServe(ctx context.Context, p *web.Pagination, format string) []map[string]interface{} {
	res := []map[string]interface{}{}
	files := LoadFiles(ctx, p, format)
	for _, f := range files {
		res = append(res, f.Rest())
	}
	return res
}
