package query

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MongoRepository[T any] struct {
	Collection *mongo.Collection
	Limit      int64
	Sort       bson.D
}

func NewMongoRepository[T any](collection *mongo.Collection) (*MongoRepository[T], error) {
	repo := &MongoRepository[T]{
		Collection: collection,
		Limit:      100,
		Sort:       bson.D{{Key: "_id", Value: 1}},
	}
	return repo, repo.validate()
}

func (r *MongoRepository[T]) GetAll(ctx context.Context) ([]T, error) {
	if err := r.validate(); err != nil {
		return nil, err
	}
	cursor, err := r.Collection.Find(ctx, bson.D{}, options.Find().SetLimit(r.Limit).SetSort(r.Sort))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var items []T
	if err := cursor.All(ctx, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *MongoRepository[T]) GetByID(ctx context.Context, id any) (T, error) {
	return r.getOne(ctx, "_id", id)
}

func (r *MongoRepository[T]) GetByUsername(ctx context.Context, username string) (T, error) {
	return r.getOne(ctx, "username", username)
}

func (r *MongoRepository[T]) GetByEmail(ctx context.Context, email string) (T, error) {
	return r.getOne(ctx, "email", email)
}

func (r *MongoRepository[T]) GetByField(ctx context.Context, field string, value any) (T, error) {
	return r.getOne(ctx, field, value)
}

func (r *MongoRepository[T]) getOne(ctx context.Context, field string, value any) (T, error) {
	var item T
	if err := r.validate(); err != nil {
		return item, err
	}
	err := r.Collection.FindOne(ctx, bson.D{{Key: field, Value: value}}).Decode(&item)
	return item, err
}

func (r *MongoRepository[T]) validate() error {
	if r.Collection == nil {
		return errors.New("query: mongo collection is nil")
	}
	if r.Limit <= 0 {
		r.Limit = 100
	}
	if len(r.Sort) == 0 {
		r.Sort = bson.D{{Key: "_id", Value: 1}}
	}
	return nil
}
