package database

import (
	"context"

	"github.com/sirupsen/logrus"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/config"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoDB connection
var MongoDB *mongo.Database

// Connect to database
func Connect() {
	opt := options.Client()

	if config.C.Mongo.User != "" && config.C.Mongo.Password != "" {
		opt.SetAuth(options.Credential{
			Username: config.C.Mongo.User,
			Password: config.C.Mongo.Password,
		})
	}

	if config.C.Mongo.Host != "" {
		opt.ApplyURI(config.C.Mongo.Host)
	}

	client, err := mongo.NewClient(opt)
	if err != nil {
		logrus.Error(err)
	}

	if err := client.Connect(context.Background()); err != nil {
		logrus.Error(err)
	}

	MongoDB = client.Database(config.C.Mongo.DB)
}

// ToBson convert data to bson document
func ToBson(d interface{}) bson.M {
	val, _ := bson.Marshal(d)
	data := new(bson.M)
	bson.Unmarshal(val, data)
	return *data
}
