package comment

import (
	"context"
	"time"

	"github.com/sirupsen/logrus"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/database"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/user"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Comment model
type Comment struct {
	ID          primitive.ObjectID `bson:"_id"`
	OwnerID     primitive.ObjectID `bson:"_owner_id"`
	EventID     primitive.ObjectID `bson:"_event_id"`
	Title       string             `bson:"title"`
	Description string             `bson:"description"`
	Created     time.Time          `bson:"created"`
}

func (c *Comment) collection() *mongo.Collection {
	return database.MongoDB.Collection("comments")
}

// Insert new comment
func (c *Comment) Insert() error {
	c.ID = primitive.NewObjectID()
	c.Created = time.Now()
	_, err := c.collection().InsertOne(context.Background(), database.ToBson(c))
	return err
}

// UpdateOne a comment
func (c *Comment) UpdateOne() error {
	_, err := c.collection().UpdateOne(context.Background(), bson.M{"_id": c.ID}, bson.M{"$set": database.ToBson(c)})
	return err
}

// UpdateMany comments
func UpdateMany(filter, update bson.M) error {
	c := new(Comment)
	_, err := c.collection().UpdateMany(context.Background(), filter, update)
	return err
}

// Save a comment insert or update
func (c *Comment) Save() error {
	if c.ID.IsZero() {
		return c.Insert()
	}
	return c.UpdateOne()
}

// DeleteOne a comment
func (c *Comment) DeleteOne() error {
	_, err := c.collection().DeleteOne(context.Background(), bson.M{"_id": c.ID})
	return err
}

// DeleteMany comment
func DeleteMany(filter bson.M) error {
	c := new(Comment)
	_, err := c.collection().DeleteMany(context.Background(), filter)
	return err
}

// Count comments
func Count(filter bson.M) int {
	c := new(Comment)
	count, _ := c.collection().CountDocuments(context.Background(), filter)
	return int(count)
}

// SetIndex create index
func SetIndex(keys bson.M, unique bool) error {
	index := mongo.IndexModel{
		Keys:    keys,
		Options: options.Index().SetUnique(unique),
	}

	c := new(Comment)
	_, err := c.collection().Indexes().CreateOne(context.Background(), index)
	return err
}

// Drop comment collection
func Drop() error {
	c := new(Comment)
	return c.collection().Drop(context.Background())
}

// FindOne comment
func FindOne(filter bson.M) (*Comment, error) {
	c := new(Comment)
	if err := c.collection().FindOne(context.Background(), filter).Decode(c); err != nil {
		return nil, err
	}
	return c, nil
}

// Find comments
func Find(filter bson.M, page, limit int, sorts ...bson.E) (comments []Comment) {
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

	c := new(Comment)
	cursor, err := c.collection().Find(context.Background(), filter, fOptions)
	if err != nil {
		logrus.Warn("getting comments ", err)
		return
	}

	for cursor.Next(context.Background()) {
		c := new(Comment)
		err := cursor.Decode(c)
		if err != nil {
			continue
		}
		comments = append(comments, *c)
	}
	return
}

// Mini data map
func (c *Comment) Mini() bson.M {
	u, err := user.FindOne(bson.M{"_id": c.OwnerID})
	if err != nil {
		u = new(user.User)
	}

	return bson.M{
		"id":          c.ID,
		"owner":       u.Mini(),
		"event_id":    c.EventID,
		"title":       c.Title,
		"description": c.Description,
		"created":     c.Created,
	}
}
