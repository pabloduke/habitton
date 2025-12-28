package database

import (
    "context"
    "fmt"
    "log"
    "time"

    "habitton/internal/data"

    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/mongo"
    "go.mongodb.org/mongo-driver/mongo/options"
)

type MongoDB struct {
	Client   *mongo.Client
	Database *mongo.Database
}

// NewMongoDB creates a new MongoDB connection
func NewMongoDB(uri, dbName string) (*MongoDB, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(uri)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Ping the database to verify connection
	err = client.Ping(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	log.Println("Successfully connected to MongoDB")

	return &MongoDB{
		Client:   client,
		Database: client.Database(dbName),
	}, nil
}

// Close disconnects from MongoDB
func (m *MongoDB) Close() error {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    return m.Client.Disconnect(ctx)
}

// FindActiveWindows reads records from the "active_windows" collection using the provided filter.
//
// Example:
//  windows, err := db.FindActiveWindows(ctx, bson.M{"class": "code"})
//
// Pass a non-nil context to control deadline/cancellation. If ctx is nil, a 5s timeout context is used.
func (m *MongoDB) FindActiveWindows(ctx context.Context, filter interface{}, opts ...*options.FindOptions) ([]data.ActiveWindowData, error) {
    if m == nil || m.Database == nil {
        return nil, fmt.Errorf("database is not initialized")
    }

    // Default context if none provided
    if ctx == nil {
        var cancel context.CancelFunc
        ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
        defer cancel()
    }

    coll := m.Database.Collection("active_windows")

    // If filter is nil, use empty filter to fetch all
    if filter == nil {
        filter = bson.D{}
    }

    cur, err := coll.Find(ctx, filter, opts...)
    if err != nil {
        return nil, fmt.Errorf("find active_windows failed: %w", err)
    }
    defer func() { _ = cur.Close(ctx) }()

    var results []data.ActiveWindowData
    for cur.Next(ctx) {
        var aw data.ActiveWindowData
        if err := cur.Decode(&aw); err != nil {
            return nil, fmt.Errorf("decode active_window document failed: %w", err)
        }
        results = append(results, aw)
    }
    if err := cur.Err(); err != nil {
        return nil, fmt.Errorf("cursor error: %w", err)
    }

    return results, nil
}
