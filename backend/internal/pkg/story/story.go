package story

import (
	"context"
	"time"

	"github.com/sirupsen/logrus"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/database"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/event"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/user"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Story model
type Story struct {
	ID             primitive.ObjectID   `bson:"_id"`
	OwnerID        primitive.ObjectID   `bson:"_owner_id"`
	EventIDs       []primitive.ObjectID `bson:"_event_ids"`
	Title          string               `bson:"title"`
	TitleENG       string               `bson:"title_eng"`
	Description    string               `bson:"description"`
	DescriptionENG string               `bson:"description_eng"`
	Created        time.Time            `bson:"created"`
}

func (s *Story) collection() *mongo.Collection {
	return database.MongoDB.Collection("stories")
}

// Insert new story
func (s *Story) Insert() error {
	s.ID = primitive.NewObjectID()
	s.Created = time.Now()
	_, err := s.collection().InsertOne(context.Background(), database.ToBson(s))
	return err
}

// UpdateOne a story
func (s *Story) UpdateOne() error {
	_, err := s.collection().UpdateOne(context.Background(), bson.M{"_id": s.ID}, bson.M{"$set": database.ToBson(s)})
	return err
}

// UpdateMany stories
func UpdateMany(filter, update bson.M) error {
	s := new(Story)
	_, err := s.collection().UpdateMany(context.Background(), filter, update)
	return err
}

// Save a story insert or update
func (s *Story) Save() error {
	if s.ID.IsZero() {
		return s.Insert()
	}
	return s.UpdateOne()
}

// DeleteOne a story
func (s *Story) DeleteOne() error {
	_, err := s.collection().DeleteOne(context.Background(), bson.M{"_id": s.ID})
	return err
}

// DeleteMany story
func DeleteMany(filter bson.M) error {
	s := new(Story)
	_, err := s.collection().DeleteMany(context.Background(), filter)
	return err
}

// Count stories
func Count(filter bson.M) int {
	s := new(Story)
	c, _ := s.collection().CountDocuments(context.Background(), filter)
	return int(c)
}

// SetIndex create index
func SetIndex(keys bson.M, unique bool) error {
	index := mongo.IndexModel{
		Keys:    keys,
		Options: options.Index().SetUnique(unique),
	}

	s := new(Story)
	_, err := s.collection().Indexes().CreateOne(context.Background(), index)
	return err
}

// Drop story collection
func Drop() error {
	s := new(Story)
	return s.collection().Drop(context.Background())
}

// FindOne story
func FindOne(filter bson.M) (*Story, error) {
	s := new(Story)
	if err := s.collection().FindOne(context.Background(), filter).Decode(s); err != nil {
		return nil, err
	}
	return s, nil
}

// Find stories
func Find(filter bson.M, page, limit int, sorts ...bson.E) (stories []Story) {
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

	s := new(Story)
	cursor, err := s.collection().Find(context.Background(), filter, fOptions)
	if err != nil {
		logrus.Warn("getting stories ", err)
		return
	}

	for cursor.Next(context.Background()) {
		s := new(Story)
		err := cursor.Decode(s)
		if err != nil {
			continue
		}
		stories = append(stories, *s)
	}
	return
}

// Mini data map
func (s *Story) Mini() bson.M {
	u, err := user.FindOne(bson.M{"_id": s.OwnerID})
	if err != nil {
		u = new(user.User)
	}

	events := []bson.M{}
	for i := range s.EventIDs {
		e, err := event.FindOne(bson.M{"_id": s.EventIDs[i]})
		if err != nil {
			continue
		}

		events = append(events, e.Mini())
	}

	return bson.M{
		"id":              s.ID,
		"owner":           u.Mini(),
		"events":          events,
		"title":           s.Title,
		"title_eng":       s.TitleENG,
		"description":     s.Description,
		"description_eng": s.DescriptionENG,
		"created":         s.Created,
	}
}
