package review

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Repository interface {
	Create(ctx context.Context, r *Review) error
	ListByBook(ctx context.Context, bookID int64, limit, offset int64) ([]Review, error)
	GetSummary(ctx context.Context, bookID int64) (*Summary, error)
}

type mongoRepo struct {
	col *mongo.Collection
}

func NewMongoRepo(db *mongo.Database) Repository {
	return &mongoRepo{
		col: db.Collection("reviews"),
	}
}

func (r *mongoRepo) Create(ctx context.Context, rev *Review) error {
	_, err := r.col.InsertOne(ctx, rev)
	return err
}

func (r *mongoRepo) ListByBook(ctx context.Context, bookID int64, limit, offset int64) ([]Review, error) {
	opts := mongoOptions(limit, offset)
	cur, err := r.col.Find(ctx, bson.M{"book_id": bookID}, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var res []Review
	for cur.Next(ctx) {
		var rev Review
		if err := cur.Decode(&rev); err != nil {
			return nil, err
		}
		res = append(res, rev)
	}
	return res, cur.Err()
}

func (r *mongoRepo) GetSummary(ctx context.Context, bookID int64) (*Summary, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"book_id": bookID}}},
		{{Key: "$group", Value: bson.M{
			"_id":   "$book_id",
			"avg":   bson.M{"$avg": "$rating"},
			"count": bson.M{"$sum": 1},
		}}},
	}
	cur, err := r.col.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	if !cur.Next(ctx) {
		return &Summary{Average: 0, Count: 0}, nil
	}
	var doc struct {
		Avg   float64 `bson:"avg"`
		Count int64   `bson:"count"`
	}
	if err := cur.Decode(&doc); err != nil {
		return nil, err
	}
	return &Summary{
		Average: doc.Avg,
		Count:   doc.Count,
	}, nil
}

func mongoOptions(limit, offset int64) *options.FindOptions {
	opts := options.Find()
	if limit > 0 {
		opts.SetLimit(limit)
	}
	if offset > 0 {
		opts.SetSkip(offset)
	}
	opts.SetSort(bson.D{{Key: "created_at", Value: -1}})
	return opts
}


