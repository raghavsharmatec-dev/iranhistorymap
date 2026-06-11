package setting

import (
	"context"

	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/database"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// Setting model
type Setting struct {
	ID             primitive.ObjectID `bson:"_id" json:"-"`
	Title          string             `bson:"title" json:"title"`
	Description    string             `bson:"description" json:"description"`
	Logo           string             `bson:"logo" json:"logo"`
	WelcomeMessage string             `bson:"welcome_message" json:"welcome_message"`
	EmailMessage   string             `bson:"email_message" json:"email_message"`
	DefaultRole    primitive.ObjectID `bson:"default_role" json:"default_role"`
}

func (s *Setting) collection() *mongo.Collection {
	return database.MongoDB.Collection("settings")
}

func (s *Setting) insertOne() error {
	s.ID = primitive.NewObjectID()
	_, err := s.collection().InsertOne(context.Background(), s.bson())
	return err
}

func (s *Setting) updateOne() error {
	_, err := s.collection().UpdateOne(context.Background(), bson.M{}, bson.M{"$set": s.bson()})
	return err
}

func findOne() (*Setting, error) {
	s := new(Setting)
	if err := s.collection().FindOne(context.Background(), bson.M{}).Decode(s); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Setting) bson() bson.M {
	val, _ := bson.Marshal(s)
	data := new(bson.M)
	bson.Unmarshal(val, data)
	return *data
}

// Setter save setting data
func (s *Setting) Setter() error {
	set, err := findOne()
	if err != nil {
		return s.insertOne()
	}

	s.ID = set.ID

	return s.updateOne()
}

// Getter get setting data
func Getter() (*Setting, error) {
	s, err := findOne()
	if err != nil {
		s = &Setting{}
		if err := s.insertOne(); err != nil {
			return nil, err
		}
	}

	return s, nil
}
