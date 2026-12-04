package database

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type WatcherSession struct {
	ID          string   `bson:"_id"`
	ChatID      int64    `bson:"chat_id"`
	TargetUID   int64    `bson:"target_uid"`
	WatcherType string   `bson:"type"`
	CustomItems []string `bson:"items"`
	SavedAt     int64    `bson:"saved_at"`
}

func watcherColl() *MongoCollection {
	if DB == nil {
		return nil
	}
	return DB.Collection("active_watchers")
}

func watcherDocID(chatID int64, t string) string {
	return fmt.Sprintf("%d_%s", chatID, t)
}

func SaveWatcher(chatID, targetUID int64, watcherType string, customItems []string) {
	coll := watcherColl()
	if coll == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	id := watcherDocID(chatID, watcherType)
	doc := WatcherSession{
		ID:          id,
		ChatID:      chatID,
		TargetUID:   targetUID,
		WatcherType: watcherType,
		CustomItems: customItems,
		SavedAt:     time.Now().Unix(),
	}
	opts := options.UpdateOne().SetUpsert(true)
	_, _ = coll.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": doc}, opts)
}

func DeleteWatcher(chatID int64, watcherType string) {
	coll := watcherColl()
	if coll == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = coll.DeleteOne(ctx, bson.M{"_id": watcherDocID(chatID, watcherType)})
}

func DeleteAllWatchers(chatID int64) {
	coll := watcherColl()
	if coll == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = coll.DeleteMany(ctx, bson.M{"chat_id": chatID})
}

func GetAllWatchers() []WatcherSession {
	coll := watcherColl()
	if coll == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cursor, err := coll.Find(ctx, bson.M{})
	if err != nil {
		return nil
	}
	defer cursor.Close(ctx)
	var sessions []WatcherSession
	_ = cursor.All(ctx, &sessions)
	return sessions
}
