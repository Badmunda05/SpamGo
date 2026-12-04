package database

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// ─────────────────────────────────────────────
// Custom List DB operations
// Collection: "custom_raid_lists"
// Doc shape: {_id: key, items: []string}
// ─────────────────────────────────────────────

func customListsColl() *MongoCollection {
	if DB == nil {
		return nil
	}
	return DB.Collection("custom_raid_lists")
}

type customListDoc struct {
	ID    string   `bson:"_id"`
	Items []string `bson:"items"`
}

// GetCustomList returns the items for a given key, or nil
func GetCustomList(ctx context.Context, key string) []string {
	coll := customListsColl()
	if coll == nil {
		return nil
	}
	var doc customListDoc
	err := coll.FindOne(ctx, bson.M{"_id": key}).Decode(&doc)
	if err != nil {
		return nil
	}
	return doc.Items
}

// AddCustomListItem appends an item and returns the new 1-based index
func AddCustomListItem(ctx context.Context, key, text string) int {
	coll := customListsColl()
	if coll == nil {
		return 0
	}
	filter := bson.M{"_id": key}
	update := bson.M{"$push": bson.M{"items": text}}
	opts := options.UpdateOne().SetUpsert(true)
	_, _ = coll.UpdateOne(ctx, filter, update, opts)
	items := GetCustomList(ctx, key)
	return len(items)
}

// RemoveCustomListItem removes item at 0-based index; returns false if out of range
func RemoveCustomListItem(ctx context.Context, key string, idx int) bool {
	items := GetCustomList(ctx, key)
	if idx < 0 || idx >= len(items) {
		return false
	}
	coll := customListsColl()
	if coll == nil {
		return false
	}
	newItems := append(items[:idx], items[idx+1:]...)
	filter := bson.M{"_id": key}
	update := bson.M{"$set": bson.M{"items": newItems}}
	_, err := coll.UpdateOne(ctx, filter, update)
	return err == nil
}
