package media

import (
	"context"
	"time"

	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/user"

	"github.com/sirupsen/logrus"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/database"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Media model
type Media struct {
	ID      primitive.ObjectID `bson:"_id"`
	OwnerID primitive.ObjectID `bson:"_owner_id"`
	OldName string             `bson:"old_name"`
	Paths   Path               `bson:"paths"`
	Type    string             `bson:"type"`
	Size    int64              `bson:"size"`
	Created time.Time          `bson:"created"`
}

func (m *Media) collection() *mongo.Collection {
	return database.MongoDB.Collection("medias")
}

// Insert new media
func (m *Media) Insert() error {
	m.ID = primitive.NewObjectID()
	m.Created = time.Now()
	_, err := m.collection().InsertOne(context.Background(), database.ToBson(m))
	return err
}

// UpdateOne a media
func (m *Media) UpdateOne() error {
	_, err := m.collection().UpdateOne(context.Background(), bson.M{"_id": m.ID}, bson.M{"$set": database.ToBson(m)})
	return err
}

// UpdateMany medias
func UpdateMany(filter, update bson.M) error {
	m := new(Media)
	_, err := m.collection().UpdateMany(context.Background(), filter, update)
	return err
}

// Save a media insert or update
func (m *Media) Save() error {
	if m.ID.IsZero() {
		return m.Insert()
	}
	return m.UpdateOne()
}

// DeleteOne a media
func (m *Media) DeleteOne() error {
	_, err := m.collection().DeleteOne(context.Background(), bson.M{"_id": m.ID})
	return err
}

// DeleteMany media
func DeleteMany(filter bson.M) error {
	m := new(Media)
	_, err := m.collection().DeleteMany(context.Background(), filter)
	return err
}

// Count medias
func Count(filter bson.M) int {
	m := new(Media)
	c, _ := m.collection().CountDocuments(context.Background(), filter)
	return int(c)
}

// SetIndex create index
func SetIndex(keys bson.M, unique bool) error {
	index := mongo.IndexModel{
		Keys:    keys,
		Options: options.Index().SetUnique(unique),
	}

	m := new(Media)
	_, err := m.collection().Indexes().CreateOne(context.Background(), index)
	return err
}

// FindOne media
func FindOne(filter bson.M) (*Media, error) {
	m := new(Media)
	if err := m.collection().FindOne(context.Background(), filter).Decode(m); err != nil {
		return nil, err
	}
	return m, nil
}

// Find medias
func Find(filter bson.M, page, limit int, sorts ...bson.E) (medias []Media) {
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

	m := new(Media)
	cursor, err := m.collection().Find(context.Background(), filter, fOptions)
	if err != nil {
		logrus.Warn("getting medias ", err)
		return
	}

	for cursor.Next(context.Background()) {
		m := new(Media)
		err := cursor.Decode(m)
		if err != nil {
			continue
		}
		medias = append(medias, *m)
	}
	return
}

// Mini data map
func (m *Media) Mini() bson.M {
	u, err := user.FindOne(bson.M{"_id": m.OwnerID})
	if err != nil {
		u = new(user.User)
	}

	return bson.M{
		"id":       m.ID,
		"owner":    u.Mini(),
		"old_name": m.OldName,
		"paths":    m.Paths.Mini(),
		"type":     m.Type,
		"size":     m.Size,
		"created":  m.Created,
	}
}
