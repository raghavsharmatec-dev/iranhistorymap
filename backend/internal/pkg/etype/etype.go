package etype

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

// Etype model
type Etype struct {
	ID                  primitive.ObjectID `bson:"_id"`
	Parent              primitive.ObjectID `bson:"parent"`
	Name                string             `bson:"name"`
	NameENG             string             `bson:"name_eng"`
	Description         string             `bson:"description"`
	DescriptionENG      string             `bson:"description_eng"`
	Icon                string             `bson:"icon"`
	BackgroundColor     string             `bson:"background_color"`
	TextColor           string             `bson:"text_color"`
	IconDark            string             `bson:"icon_dark"`
	BackgroundColorDark string             `bson:"background_color_dark"`
	TextColorDark       string             `bson:"text_color_dark"`
	Created             time.Time          `bson:"created"`
}

func (e *Etype) collection() *mongo.Collection {
	return database.MongoDB.Collection("etypes")
}

// Insert new etype
func (e *Etype) Insert() error {
	e.ID = primitive.NewObjectID()
	e.Created = time.Now()
	_, err := e.collection().InsertOne(context.Background(), database.ToBson(e))
	return err
}

// UpdateOne a etype
func (e *Etype) UpdateOne() error {
	_, err := e.collection().UpdateOne(context.Background(), bson.M{"_id": e.ID}, bson.M{"$set": database.ToBson(e)})
	return err
}

// UpdateMany etypes
func UpdateMany(filter, update bson.M) error {
	e := new(Etype)
	_, err := e.collection().UpdateMany(context.Background(), filter, update)
	return err
}

// Save a etype insert or update
func (e *Etype) Save() error {
	if e.ID.IsZero() {
		return e.Insert()
	}
	return e.UpdateOne()
}

// DeleteOne a etype
func (e *Etype) DeleteOne() error {
	_, err := e.collection().DeleteOne(context.Background(), bson.M{"_id": e.ID})
	return err
}

// DeleteMany etype
func DeleteMany(filter bson.M) error {
	e := new(Etype)
	_, err := e.collection().DeleteMany(context.Background(), filter)
	return err
}

// Count etypes
func Count(filter bson.M) int {
	e := new(Etype)
	c, _ := e.collection().CountDocuments(context.Background(), filter)
	return int(c)
}

// SetIndex create index
func SetIndex(keys bson.M, unique bool) error {
	index := mongo.IndexModel{
		Keys:    keys,
		Options: options.Index().SetUnique(unique),
	}

	e := new(Etype)
	_, err := e.collection().Indexes().CreateOne(context.Background(), index)
	return err
}

// Drop eventType collection
func Drop() error {
	e := new(Etype)
	return e.collection().Drop(context.Background())
}

// FindOne etype
func FindOne(filter bson.M) (*Etype, error) {
	e := new(Etype)
	if err := e.collection().FindOne(context.Background(), filter).Decode(e); err != nil {
		return nil, err
	}
	return e, nil
}

// Find etypes
func Find(filter bson.M, page, limit int, sorts ...bson.E) (etypes []Etype) {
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

	e := new(Etype)
	cursor, err := e.collection().Find(context.Background(), filter, fOptions)
	if err != nil {
		logrus.Warn("getting etypes ", err)
		return
	}

	for cursor.Next(context.Background()) {
		e := new(Etype)
		err := cursor.Decode(e)
		if err != nil {
			continue
		}
		etypes = append(etypes, *e)
	}
	return
}

// Mini data map
func (e *Etype) Mini() bson.M {
	parent := bson.M{}
	if parentType, err := FindOne(bson.M{"_id": e.Parent}); err == nil {
		parent = bson.M{
			"id":                    parentType.ID,
			"name":                  parentType.Name,
			"name_eng":              parentType.NameENG,
			"description":           parentType.Description,
			"description_eng":       parentType.DescriptionENG,
			"icon":                  parentType.Icon,
			"background_color":      parentType.BackgroundColor,
			"text_color":            parentType.TextColor,
			"icon_dark":             parentType.IconDark,
			"background_color_dark": parentType.BackgroundColorDark,
			"text_color_dark":       parentType.TextColorDark,
			"created":               parentType.Created,
		}
	}

	return bson.M{
		"id":                    e.ID,
		"parent":                parent,
		"name":                  e.Name,
		"name_eng":              e.NameENG,
		"description":           e.Description,
		"description_eng":       e.DescriptionENG,
		"icon":                  e.Icon,
		"background_color":      e.BackgroundColor,
		"text_color":            e.TextColor,
		"icon_dark":             e.IconDark,
		"background_color_dark": e.BackgroundColorDark,
		"text_color_dark":       e.TextColorDark,
		"created":               e.Created,
	}
}
