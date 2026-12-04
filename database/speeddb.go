package database

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type speedDoc struct {
	ID   string  `bson:"_id"`
	Mult float64 `bson:"mult"`
}

func speedColl() *MongoCollection {
	if DB == nil {
		return nil
	}
	return DB.Collection("speed_settings")
}

// SaveSpeed stores the global speed multiplier to MongoDB.
func SaveSpeed(mult float64) {
	coll := speedColl()
	if coll == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	opts := options.UpdateOne().SetUpsert(true)
	_, _ = coll.UpdateOne(ctx,
		bson.M{"_id": "global"},
		bson.M{"$set": bson.M{"mult": mult}},
		opts,
	)
}

// LoadSpeed returns the stored speed multiplier, or 1.0 if not set.
func LoadSpeed() float64 {
	coll := speedColl()
	if coll == nil {
		return 1.0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var doc speedDoc
	if err := coll.FindOne(ctx, bson.M{"_id": "global"}).Decode(&doc); err != nil {
		return 1.0
	}
	if doc.Mult <= 0 {
		return 1.0
	}
	return doc.Mult
}
