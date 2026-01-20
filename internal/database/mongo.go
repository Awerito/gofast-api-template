package database

import (
  "context"
  "log"
  "time"

  "github.com/Awerito/gofast/internal/config"
  "go.mongodb.org/mongo-driver/mongo"
  "go.mongodb.org/mongo-driver/mongo/options"
)

var (
  Client *mongo.Client
  DB     *mongo.Database
)

func Connect() error {
  ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
  defer cancel()

  clientOptions := options.Client().ApplyURI(config.C.MongoURI)
  client, err := mongo.Connect(ctx, clientOptions)
  if err != nil {
    return err
  }

  // Ping to verify connection
  if err := client.Ping(ctx, nil); err != nil {
    return err
  }

  Client = client
  DB = client.Database(extractDBName(config.C.MongoURI))

  log.Printf("Connected to MongoDB: %s", config.C.MongoURI)
  return nil
}

func Disconnect() error {
  if Client == nil {
    return nil
  }

  ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
  defer cancel()

  return Client.Disconnect(ctx)
}

func Collection(name string) *mongo.Collection {
  return DB.Collection(name)
}

// extractDBName extracts database name from MongoDB URI
// mongodb://localhost:27017/gofast -> gofast
func extractDBName(uri string) string {
  // Simple extraction - takes last part after /
  // For more complex URIs, consider using a proper parser
  for i := len(uri) - 1; i >= 0; i-- {
    if uri[i] == '/' {
      dbName := uri[i+1:]
      // Remove query parameters if present
      for j, c := range dbName {
        if c == '?' {
          return dbName[:j]
        }
      }
      return dbName
    }
  }
  return "gofast"
}
