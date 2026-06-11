package option

import (
	"context"

	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/database"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// Option model
type Option struct {
	ID          primitive.ObjectID `bson:"_id"`
	Title       string             `bson:"title"`
	Description string             `bson:"description"`
}

func (o *Option) collection() *mongo.Collection {
	return database.MongoDB.Collection("options")
}

// Insert new option
func (o *Option) Insert() error {
	o.ID = primitive.NewObjectID()
	_, err := o.collection().InsertOne(context.Background(), database.ToBson(o))
	return err
}

// UpdateOne a option
func (o *Option) UpdateOne() error {
	_, err := o.collection().UpdateOne(context.Background(), bson.M{"_id": o.ID}, bson.M{"$set": database.ToBson(o)})
	return err
}

// Save a option insert or update
func (o *Option) Save() error {
	if o.ID.IsZero() {
		return o.Insert()
	}
	return o.UpdateOne()
}

// FindOne option
func FindOne() (*Option, error) {
	o := new(Option)
	if err := o.collection().FindOne(context.Background(), bson.M{}).Decode(o); err != nil {
		return nil, err
	}
	return o, nil
}

// Mini data map
func (o *Option) Mini() bson.M {
	return bson.M{
		"id":          o.ID,
		"title":       o.Title,
		"description": o.Description,
	}
}
