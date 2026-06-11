package user

import (
	"context"
	"time"

	"github.com/sirupsen/logrus"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/database"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/role"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// User model
type User struct {
	ID          primitive.ObjectID `bson:"_id"`
	RoleID      primitive.ObjectID `bson:"_role_id"`
	Firstname   string             `bson:"firstname"`
	Lastname    string             `bson:"lastname"`
	Description string             `bson:"description"`
	Email       string             `bson:"email"`
	Password    string             `bson:"password"`
	Thumbnail   string             `bson:"thumbnail"`
	Created     time.Time          `bson:"created"`
}

func (u *User) collection() *mongo.Collection {
	return database.MongoDB.Collection("users")
}

// Insert new user
func (u *User) Insert() error {
	u.ID = primitive.NewObjectID()
	u.Created = time.Now()
	_, err := u.collection().InsertOne(context.Background(), database.ToBson(u))
	return err
}

// UpdateOne a user
func (u *User) UpdateOne() error {
	_, err := u.collection().UpdateOne(context.Background(), bson.M{"_id": u.ID}, bson.M{"$set": database.ToBson(u)})
	return err
}

// UpdateMany users
func UpdateMany(filter, update bson.M) error {
	u := new(User)
	_, err := u.collection().UpdateMany(context.Background(), filter, update)
	return err
}

// Save a user insert or update
func (u *User) Save() error {
	if u.ID.IsZero() {
		return u.Insert()
	}
	return u.UpdateOne()
}

// DeleteOne a user
func (u *User) DeleteOne() error {
	_, err := u.collection().DeleteOne(context.Background(), bson.M{"_id": u.ID})
	return err
}

// DeleteMany user
func DeleteMany(filter bson.M) error {
	u := new(User)
	_, err := u.collection().DeleteMany(context.Background(), filter)
	return err
}

// Count users
func Count(filter bson.M) int {
	u := new(User)
	c, _ := u.collection().CountDocuments(context.Background(), filter)
	return int(c)
}

// SetIndex create index
func SetIndex(keys bson.M, unique bool) error {
	index := mongo.IndexModel{
		Keys:    keys,
		Options: options.Index().SetUnique(unique),
	}

	u := new(User)
	_, err := u.collection().Indexes().CreateOne(context.Background(), index)
	return err
}

// Drop users collection
func Drop() error {
	u := new(User)
	return u.collection().Drop(context.Background())
}

// FindOne user
func FindOne(filter bson.M) (*User, error) {
	u := new(User)
	if err := u.collection().FindOne(context.Background(), filter).Decode(u); err != nil {
		return nil, err
	}
	return u, nil
}

// Find users
func Find(filter bson.M, page, limit int, sorts ...bson.E) (users []User) {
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

	u := new(User)
	cursor, err := u.collection().Find(context.Background(), filter, fOptions)
	if err != nil {
		logrus.Warn("getting users ", err)
		return
	}

	for cursor.Next(context.Background()) {
		u := new(User)
		err := cursor.Decode(u)
		if err != nil {
			continue
		}
		users = append(users, *u)
	}
	return
}

// Mini data map
func (u *User) Mini() bson.M {
	r, err := role.FindOne(bson.M{"_id": u.RoleID})
	if err != nil {
		r = new(role.Role)
	}

	return bson.M{
		"id":          u.ID,
		"role":        r.Mini(),
		"firstname":   u.Firstname,
		"lastname":    u.Lastname,
		"description": u.Description,
		"email":       u.Email,
		"thumbnail":   u.Thumbnail,
		"created":     u.Created,
	}
}
