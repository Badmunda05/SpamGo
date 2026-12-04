package database

import (
	"context"
	"log/slog"
	"pbxgo/config"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// MongoCollection is a type alias so other files in this package can use it
type MongoCollection = mongo.Collection

// DB wraps the database with a Collection helper
var DB *dbWrapper

type dbWrapper struct {
	database *mongo.Database
}

func (d *dbWrapper) Collection(name string) *MongoCollection {
	if d == nil || d.database == nil {
		return nil
	}
	return d.database.Collection(name)
}

var (
	client         *mongo.Client
	SudoCollection *mongo.Collection
)

func Init() {
	if config.AppConfig.MongoURL == "" {
		slog.Warn("MONGO_URL not set — running with in-memory sudo users only")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var err error
	client, err = mongo.Connect(options.Client().ApplyURI(config.AppConfig.MongoURL))
	if err != nil {
		slog.Error("MongoDB connect failed", "error", err)
		return
	}

	if err = client.Ping(ctx, nil); err != nil {
		slog.Error("MongoDB ping failed", "error", err)
		client = nil
		return
	}

	mdb := client.Database("pbxgo")
	SudoCollection = mdb.Collection("sudo_users")
	DB = &dbWrapper{database: mdb}
	slog.Info("MongoDB connected successfully")
}

func Disconnect() {
	if client != nil {
		_ = client.Disconnect(context.Background())
	}
}

func IsConnected() bool {
	return client != nil
}
