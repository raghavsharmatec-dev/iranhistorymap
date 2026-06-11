package role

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

// Role model
type Role struct {
	ID      primitive.ObjectID `bson:"_id"`
	Name    string             `bson:"name"`
	Slug    string             `bson:"slug"`
	Super   bool               `bson:"super"`
	Actions []string           `bson:"actions"`
	Created time.Time          `bson:"created"`
}

func (r *Role) collection() *mongo.Collection {
	return database.MongoDB.Collection("roles")
}

// Insert new role
func (r *Role) Insert() error {
	r.ID = primitive.NewObjectID()
	r.Created = time.Now()
	_, err := r.collection().InsertOne(context.Background(), database.ToBson(r))
	return err
}

// UpdateOne a role
func (r *Role) UpdateOne() error {
	_, err := r.collection().UpdateOne(context.Background(), bson.M{"_id": r.ID}, bson.M{"$set": database.ToBson(r)})
	return err
}

// UpdateMany roles
func UpdateMany(filter, update bson.M) error {
	r := new(Role)
	_, err := r.collection().UpdateMany(context.Background(), filter, update)
	return err
}

// Save a role insert or update
func (r *Role) Save() error {
	if r.ID.IsZero() {
		return r.Insert()
	}
	return r.UpdateOne()
}

// DeleteOne a role
func (r *Role) DeleteOne() error {
	_, err := r.collection().DeleteOne(context.Background(), bson.M{"_id": r.ID})
	return err
}

// DeleteMany role
func DeleteMany(filter bson.M) error {
	r := new(Role)
	_, err := r.collection().DeleteMany(context.Background(), filter)
	return err
}

// Count roles
func Count(filter bson.M) int {
	r := new(Role)
	c, _ := r.collection().CountDocuments(context.Background(), filter)
	return int(c)
}

// SetIndex create index
func SetIndex(keys bson.M, unique bool) error {
	index := mongo.IndexModel{
		Keys:    keys,
		Options: options.Index().SetUnique(unique),
	}

	r := new(Role)
	_, err := r.collection().Indexes().CreateOne(context.Background(), index)
	return err
}

// Drop roles collection
func Drop() error {
	r := new(Role)
	return r.collection().Drop(context.Background())
}

// FindOne role
func FindOne(filter bson.M) (*Role, error) {
	r := new(Role)
	if err := r.collection().FindOne(context.Background(), filter).Decode(r); err != nil {
		return nil, err
	}
	return r, nil
}

// Find roles
func Find(filter bson.M, page, limit int, sorts ...bson.E) (roles []Role) {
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

	r := new(Role)
	cursor, err := r.collection().Find(context.Background(), filter, fOptions)
	if err != nil {
		logrus.Warn("getting roles ", err)
		return
	}

	for cursor.Next(context.Background()) {
		r := new(Role)
		err := cursor.Decode(r)
		if err != nil {
			continue
		}
		roles = append(roles, *r)
	}
	return
}

// Mini data map
func (r *Role) Mini() bson.M {
	return bson.M{
		"id":      r.ID,
		"name":    r.Name,
		"slug":    r.Slug,
		"super":   r.Super,
		"actions": r.Actions,
		"created": r.Created,
	}
}
