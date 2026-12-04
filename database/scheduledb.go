package database

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type ScheduledTaskDoc struct {
	ID     string    `bson:"_id"`
	ChatID int64     `bson:"chat_id"`
	RunAt  time.Time `bson:"run_at"`
	HhMM   string    `bson:"hhmm"`
}

func schedColl() *MongoCollection {
	if DB == nil {
		return nil
	}
	return DB.Collection("scheduled_tasks")
}

func SaveScheduledTask(ctx context.Context, id string, chatID int64, runAt time.Time, hhMM string) {
	coll := schedColl()
	if coll == nil {
		return
	}
	doc := ScheduledTaskDoc{ID: id, ChatID: chatID, RunAt: runAt, HhMM: hhMM}
	_, _ = coll.InsertOne(ctx, doc)
}

func DeleteScheduledTask(ctx context.Context, id string) {
	coll := schedColl()
	if coll == nil {
		return
	}
	_, _ = coll.DeleteOne(ctx, bson.M{"_id": id})
}

func GetPendingScheduledTasks(ctx context.Context) []ScheduledTaskDoc {
	coll := schedColl()
	if coll == nil {
		return nil
	}
	cursor, err := coll.Find(ctx, bson.M{"run_at": bson.M{"$gt": time.Now()}})
	if err != nil {
		return nil
	}
	defer cursor.Close(ctx)
	var docs []ScheduledTaskDoc
	_ = cursor.All(ctx, &docs)
	return docs
}
