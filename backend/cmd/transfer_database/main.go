package main

import (
	"context"
	"flag"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/config"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/database"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/etype"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/event"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/tag"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/pkg/cedate"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/pkg/slug"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type oldTagModel struct {
	ID        primitive.ObjectID `bson:"_id"`
	Name      string             `bson:"name"`
	CreatedAt time.Time          `bson:"createdAt"`
}

type oldEventModel struct {
	ID         primitive.ObjectID   `bson:"_id"`
	Type       string               `bson:"type"`
	Exactitude string               `bson:"exactitude"`
	Color      string               `bson:"color"`
	Zoom       string               `bson:"zoom"`
	Tags       []primitive.ObjectID `bson:"tags"`
	StartDate  string               `bson:"startDate"`
	EndDate    string               `bson:"endDate"`
	Detail     string               `bson:"detail"`
	Title      string               `bson:"title"`
	CreatedAt  time.Time            `bson:"createdAt"`
}

func main() {
	// get new owner for event
	newOwner := flag.String("o", "", "new event owner object id")
	flag.Parse()

	// convert string id to object id
	id, err := primitive.ObjectIDFromHex(*newOwner)
	if err != nil {
		logrus.Error("not valid owner id")
		return
	}

	// load config file
	config.Load()
	// database connection
	database.Connect()

	// drop collections
	tag.Drop()
	etype.Drop()
	event.Drop()

	// transfer old tag collection to new collection
	transferTagCollection("t")

	// transfer old event collection to new collection
	transferEventCollection("e", id)
}

func fixDate(d string) string {
	exist := strings.Contains(d, "-")

	date := strings.Split(strings.Trim(d, "-"), "/")
	if len(date) == 1 {
		date = append(date, "01")
	}

	yearLength := 4 - len(date[0])
	for i := 0; i < yearLength; i++ {
		date[0] = "0" + date[0]
	}

	monthLength := 2 - len(date[1])
	for i := 0; i < monthLength; i++ {
		date[1] = "0" + date[1]
	}

	if exist {
		date[0] = "-" + date[0]
	}

	return strings.Join(date, "-")
}

func transferTagCollection(oldCollectionName string) {
	cursor, err := database.MongoDB.Collection(oldCollectionName).Find(context.Background(), bson.M{})
	if err != nil {
		logrus.Error("can't find old tag")
	}

	var result []oldTagModel
	for cursor.Next(context.Background()) {
		t := new(oldTagModel)

		if err := cursor.Decode(t); err != nil {
			logrus.Error("can't decode to old tag model")
			continue
		}

		result = append(result, *t)
	}

	for _, r := range result {
		t := &tag.Tag{
			ID:      r.ID,
			NameENG: r.Name,
			Slug:    slug.Generate(r.Name),
			Created: r.CreatedAt,
		}

		_, err := database.MongoDB.Collection("tags").InsertOne(context.Background(), database.ToBson(t))
		if err != nil {
			logrus.Error("can't insert to tag collections")
		}
	}
}

func transferEventCollection(oldCollectionName string, newOwner primitive.ObjectID) {
	cursor, err := database.MongoDB.Collection(oldCollectionName).Find(context.Background(), bson.M{})
	if err != nil {
		logrus.Error("can't find old event")
	}

	var result []oldEventModel
	for cursor.Next(context.Background()) {
		e := new(oldEventModel)

		if err := cursor.Decode(e); err != nil {
			logrus.Error("can't decode to old event model")
			continue
		}

		result = append(result, *e)
	}

	for _, r := range result {
		// convert time string to time model
		start, err := cedate.ParseWithLayout("2006-01", fixDate(r.StartDate))
		if err != nil {
			logrus.Error("can't convert start string to time model")
		}

		end, err := cedate.ParseWithLayout("2006-01", fixDate(r.EndDate))
		if err != nil {
			logrus.Error("can't convert end string to time model")
		}

		if r.EndDate == "" {
			end = start
		}

		// find or create event type
		eventType := new(etype.Etype)
		if err := database.MongoDB.Collection("etypes").FindOne(context.Background(), bson.M{"name_eng": r.Type}).Decode(eventType); err != nil {
			if r.Type != "" {
				eventType.ID = primitive.NewObjectID()
				eventType.NameENG = r.Type
				eventType.Created = time.Now()

				_, err := database.MongoDB.Collection("etypes").InsertOne(context.Background(), database.ToBson(eventType))
				if err != nil {
					logrus.Error("can't insert event tag")
				}
			}
		}

		e := &event.Event{
			ID:         r.ID,
			OwnerID:    newOwner,
			Title:      "",
			TitleENG:   r.Title,
			Content:    "",
			ContentENG: r.Detail,
			StartDate:  start,
			EndDate:    end,
			TypeID:     eventType.ID,
			Exactitude: r.Exactitude,
			Color:      r.Color,
			Zoom:       r.Zoom,
			TagIDs:     r.Tags,
			Created:    r.CreatedAt,
		}

		if _, err := database.MongoDB.Collection("events").InsertOne(context.Background(), database.ToBson(e)); err != nil {
			logrus.Error("can't insert to event collections")
		}
	}
}
