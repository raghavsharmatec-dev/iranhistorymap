package tag

import (
	"context"
	"time"

	"github.com/sirupsen/logrus"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/database"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Tag model
type Tag struct {
	ID      primitive.ObjectID `bson:"_id"`
	Parent  primitive.ObjectID `bson:"parent"`
	Name    string             `bson:"name"`
	NameENG string             `bson:"name_eng"`
	Slug    string             `bson:"slug"`
	Created time.Time          `bson:"created"`
}

func (t *Tag) collection() *mongo.Collection {
	return database.MongoDB.Collection("tags")
}

// Insert new tag
func (t *Tag) Insert() error {
	t.ID = primitive.NewObjectID()
	t.Created = time.Now()
	_, err := t.collection().InsertOne(context.Background(), database.ToBson(t))
	return err
}

// UpdateOne a tag
func (t *Tag) UpdateOne() error {
	_, err := t.collection().UpdateOne(context.Background(), bson.M{"_id": t.ID}, bson.M{"$set": database.ToBson(t)})
	return err
}

// UpdateMany tags
func UpdateMany(filter, update bson.M) error {
	t := new(Tag)
	_, err := t.collection().UpdateMany(context.Background(), filter, update)
	return err
}

// Save a tag insert or update
func (t *Tag) Save() error {
	if t.ID.IsZero() {
		return t.Insert()
	}
	return t.UpdateOne()
}

// DeleteOne a tag
func (t *Tag) DeleteOne() error {
	_, err := t.collection().DeleteOne(context.Background(), bson.M{"_id": t.ID})
	return err
}

// DeleteMany tag
func DeleteMany(filter bson.M) error {
	t := new(Tag)
	_, err := t.collection().DeleteMany(context.Background(), filter)
	return err
}

// Count tags
func Count(filter bson.M) int {
	t := new(Tag)
	c, _ := t.collection().CountDocuments(context.Background(), filter)
	return int(c)
}

// SetIndex create index
func SetIndex(keys bson.M, unique bool) error {
	index := mongo.IndexModel{
		Keys:    keys,
		Options: options.Index().SetUnique(unique),
	}

	t := new(Tag)
	_, err := t.collection().Indexes().CreateOne(context.Background(), index)
	return err
}

// Drop tag collection
func Drop() error {
	t := new(Tag)
	return t.collection().Drop(context.Background())
}

// FindOne tag
func FindOne(filter bson.M) (*Tag, error) {
	t := new(Tag)
	if err := t.collection().FindOne(context.Background(), filter).Decode(t); err != nil {
		return nil, err
	}
	return t, nil
}

// Find tags
func Find(filter bson.M, page, limit int, sorts ...bson.E) (tags []Tag) {
	var sort bson.D
	fOptions := options.Find()
	if len(sorts) < 1 {
		sort = append(sort, bson.E{Key: "created", Value: -1})
	}

	sort = append(sort, sorts...)
	fOptions.SetSort(sort)

	if limit > 0 {
		fOptions.SetLimit(int64(limit))
	}

	if page > 1 {
		fOptions.SetSkip(int64((page - 1) * limit))
	}

	t := new(Tag)
	cursor, err := t.collection().Find(context.Background(), filter, fOptions)
	if err != nil {
		logrus.Warn("getting tags ", err)
		return
	}

	for cursor.Next(context.Background()) {
		t := new(Tag)
		err := cursor.Decode(t)
		if err != nil {
			continue
		}
		tags = append(tags, *t)
	}
	return
}

// Mini data map
func (t *Tag) Mini() bson.M {
	resp := bson.M{
		"id":       t.ID,
		"name":     t.Name,
		"name_eng": t.NameENG,
		"slug":     t.Slug,
		"created":  t.Created,
	}

	if parentTag, err := FindOne(bson.M{"_id": t.Parent}); err == nil {
		resp["parent"] = bson.M{
			"id":       parentTag.ID.Hex(),
			"name":     parentTag.Name,
			"name_eng": parentTag.NameENG,
		}
	}

	return resp
}
