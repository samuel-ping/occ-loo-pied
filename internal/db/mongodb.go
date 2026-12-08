package db

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// For docker compose
const MONGODB_URI = "mongodb://root:password@db:27017"

const DB = "occloopied"
const COLLECTION = "metrics"

type MongoClient struct {
	client *mongo.Client
}

func NewMongoClient() (*MongoClient, error) {
	log.Println("Connecting to MongoDB")
	client, err := mongo.Connect(options.Client().ApplyURI(MONGODB_URI))
	if err != nil {
		log.Printf("Error connecting to MongoDB: %v\n", err)
		return nil, err
	}

	mongoClient := &MongoClient{
		client: client,
	}

	log.Printf("Connected to MongoDB database %s\n", DB)
	return mongoClient, nil
}

func (m *MongoClient) Disconnect(ctx context.Context) {
	if err := m.client.Disconnect(ctx); err != nil {
		log.Printf("Error disconnecting from MongoDB: %v\n", err)
		return
	}
	log.Println("Disconnected from MongoDB")
}

func (m *MongoClient) AddOccupiedMetric(startTime *time.Time, endTime *time.Time) error {
	duration := endTime.Sub(*startTime)

	res, err := m.client.Database(DB).Collection(COLLECTION).InsertOne(
		context.Background(),
		map[string]interface{}{
			"startTime": startTime,
			"endTime":   endTime,
			"duration":  duration,
			"status":    STATUS_CLOSED,
		},
	)
	if err != nil {
		return err
	}

	log.Printf("Inserted metric %v\n", res.InsertedID)
	return nil
}

func (m *MongoClient) GetMetrics(skip int64, limit int64) ([]Metric, error) {
	filter := bson.D{}
	sort := bson.D{{Key: START_TIME_FIELD, Value: -1}}
	opts := options.Find().SetSkip(skip).SetLimit(limit).SetSort(sort)
	cursor, err := m.client.Database(DB).Collection(COLLECTION).Find(context.Background(), filter, opts)
	if err != nil {
		return nil, err
	}

	var metrics []Metric
	if err = cursor.All(context.Background(), &metrics); err != nil {
		return nil, err
	}

	log.Printf("Fetched %d metrics (skip=%d limit=%d)\n", len(metrics), skip, limit)
	return metrics, nil
}

func (m *MongoClient) GetAllMetrics() ([]Metric, error) {
	sort := bson.D{{Key: START_TIME_FIELD, Value: 1}}
	opts := options.Find().SetSort(sort)
	cursor, err := m.client.Database(DB).Collection(COLLECTION).Find(context.Background(), bson.D{}, opts)
	if err != nil {
		return nil, err
	}

	var metrics []Metric
	if err = cursor.All(context.Background(), &metrics); err != nil {
		return nil, err
	}

	log.Printf("Fetched all %d metrics\n", len(metrics))
	return metrics, nil
}

func (m *MongoClient) ClearMetricEndTimeAndDuration(id bson.ObjectID) error {
	update := bson.D{
		{Key: SET, Value: bson.D{{Key: STATUS_FIELD, Value: STATUS_CLEARED}}},
		{Key: UNSET, Value: bson.D{{Key: END_TIME_FIELD, Value: ""}, {Key: DURATION_FIELD, Value: ""}}},
	}
	res, err := m.client.Database(DB).Collection(COLLECTION).UpdateByID(context.Background(), id, update)
	if err != nil {
		return err
	}

	log.Printf(
		"Cleared metric %s: matched=%d modified=%d\n",
		id.Hex(), res.MatchedCount, res.ModifiedCount,
	)
	return nil
}

func (m *MongoClient) ReviewMetric(id bson.ObjectID, confirmed bool) error {
	reviewedAt := time.Now()
	status := STATUS_CLOSED
	if !confirmed {
		status = STATUS_CLEARED
	}

	update := bson.D{
		{Key: SET, Value: bson.D{
			{Key: STATUS_FIELD, Value: status},
			{Key: REVIEWED_AT_FIELD, Value: reviewedAt},
		}},
	}
	if !confirmed {
		update = append(update, bson.E{
			Key:   UNSET,
			Value: bson.D{{Key: END_TIME_FIELD, Value: ""}, {Key: DURATION_FIELD, Value: ""}},
		})
	}

	res, err := m.client.Database(DB).Collection(COLLECTION).UpdateByID(context.Background(), id, update)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}

	log.Printf(
		"Reviewed metric %s: status=%s matched=%d modified=%d\n",
		id.Hex(), status, res.MatchedCount, res.ModifiedCount,
	)
	return nil
}

func (m *MongoClient) DeleteMetric(id bson.ObjectID) (bool, error) {
	filter := bson.D{{Key: ID_FIELD, Value: id}}
	res, err := m.client.Database(DB).Collection(COLLECTION).DeleteOne(context.Background(), filter)
	if err != nil {
		return false, err
	}

	log.Printf("Deleted %d metric(s) with id %s\n", res.DeletedCount, id.Hex())
	if res.DeletedCount == 0 {
		return false, nil
	}
	return true, nil
}

func (m *MongoClient) DocumentCount() (int64, error) {
	res, err := m.client.Database(DB).Collection(COLLECTION).CountDocuments(context.Background(), bson.D{})
	if err != nil {
		return -1, err
	}

	log.Printf("Metric document count: %d\n", res)
	return res, nil
}
