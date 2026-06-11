package event

import (
	"context"
	"time"

	"github.com/sirupsen/logrus"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/database"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/etype"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/tag"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/user"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Event model
type Event struct {
	ID         primitive.ObjectID   `bson:"_id"`
	OwnerID    primitive.ObjectID   `bson:"_owner_id"`
	Title      string               `bson:"title"`
	TitleENG   string               `bson:"title_eng"`
	Content    string               `bson:"content"`
	ContentENG string               `bson:"content_eng"`
	StartDate  time.Time            `bson:"start_date"`
	EndDate    time.Time            `bson:"end_date"`
	TypeID     primitive.ObjectID   `bson:"_type_id"`
	Exactitude string               `bson:"exactitude"`
	Color      string               `bson:"color"`
	Zoom       string               `bson:"zoom"`
	Iranica    string               `bson:"iranica"`
	Wikipedia  string               `bson:"wikipedia"`
	TagIDs     []primitive.ObjectID `bson:"_tag_ids"`
	Draft      bool                 `bson:"draft"`
	Map        string               `bson:"map"`
	Thumbnails []string             `bson:"thumbnails"`
	Created    time.Time            `bson:"created"`
}

func (e *Event) collection() *mongo.Collection {
	return database.MongoDB.Collection("events")
}

// Insert new event
func (e *Event) Insert() error {
	e.ID = primitive.NewObjectID()
	e.Created = time.Now()
	_, err := e.collection().InsertOne(context.Background(), database.ToBson(e))
	return err
}

// UpdateOne a event
func (e *Event) UpdateOne() error {
	_, err := e.collection().UpdateOne(context.Background(), bson.M{"_id": e.ID}, bson.M{"$set": database.ToBson(e)})
	return err
}

// UpdateMany events
func UpdateMany(filter, update bson.M) error {
	e := new(Event)
	_, err := e.collection().UpdateMany(context.Background(), filter, update)
	return err
}

// Save a event insert or update
func (e *Event) Save() error {
	if e.ID.IsZero() {
		return e.Insert()
	}
	return e.UpdateOne()
}

// DeleteOne a event
func (e *Event) DeleteOne() error {
	_, err := e.collection().DeleteOne(context.Background(), bson.M{"_id": e.ID})
	return err
}

// DeleteMany event
func DeleteMany(filter bson.M) error {
	e := new(Event)
	_, err := e.collection().DeleteMany(context.Background(), filter)
	return err
}

// Count events
func Count(filter bson.M) int {
	e := new(Event)
	c, _ := e.collection().CountDocuments(context.Background(), filter)
	return int(c)
}

// SetIndex create index
func SetIndex(keys bson.M, unique bool) error {
	index := mongo.IndexModel{
		Keys:    keys,
		Options: options.Index().SetUnique(unique),
	}

	e := new(Event)
	_, err := e.collection().Indexes().CreateOne(context.Background(), index)
	return err
}

// Drop event collection
func Drop() error {
	e := new(Event)
	return e.collection().Drop(context.Background())
}

// FindOne event
func FindOne(filter bson.M) (*Event, error) {
	e := new(Event)
	if err := e.collection().FindOne(context.Background(), filter).Decode(e); err != nil {
		return nil, err
	}
	return e, nil
}

// Find events
func Find(filter bson.M, page, limit int, sorts ...bson.E) (events []Event) {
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

	e := new(Event)
	cursor, err := e.collection().Find(context.Background(), filter, fOptions)
	if err != nil {
		logrus.Warn("getting events ", err)
		return
	}

	for cursor.Next(context.Background()) {
		e := new(Event)
		err := cursor.Decode(e)
		if err != nil {
			continue
		}
		events = append(events, *e)
	}
	return
}

// Mini data map
func (e *Event) Mini() bson.M {
	u, err := user.FindOne(bson.M{"_id": e.OwnerID})
	if err != nil {
		u = new(user.User)
	}

	et, err := etype.FindOne(bson.M{"_id": e.TypeID})
	if err != nil {
		et = new(etype.Etype)
	}

	tags := []bson.M{}
	for i := range e.TagIDs {
		t, err := tag.FindOne(bson.M{"_id": e.TagIDs[i]})
		if err != nil {
			continue
		}

		tags = append(tags, t.Mini())
	}

	return bson.M{
		"id":          e.ID,
		"owner":       u.Mini(),
		"title":       e.Title,
		"title_eng":   e.TitleENG,
		"content":     e.Content,
		"content_eng": e.ContentENG,
		"start_date":  e.StartDate.Format(time.RFC3339Nano),
		"end_date":    e.EndDate.Format(time.RFC3339Nano),
		"type":        et.Mini(),
		"exactitude":  e.Exactitude,
		"color":       e.Color,
		"zoom":        e.Zoom,
		"iranica":     e.Iranica,
		"wikipedia":   e.Wikipedia,
		"tags":        tags,
		"draft":       e.Draft,
		"map":         e.Map,
		"thumbnails":  e.Thumbnails,
		"created":     e.Created,
	}
}
