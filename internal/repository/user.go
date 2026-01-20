package repository

import (
  "context"
  "errors"

  "github.com/Awerito/gofast/internal/auth"
  "github.com/Awerito/gofast/internal/database"
  "github.com/Awerito/gofast/internal/models"
  "go.mongodb.org/mongo-driver/bson"
  "go.mongodb.org/mongo-driver/bson/primitive"
  "go.mongodb.org/mongo-driver/mongo"
)

var (
  ErrUserNotFound      = errors.New("user not found")
  ErrUserAlreadyExists = errors.New("user already exists")
)

const usersCollection = "users"

// GetUserByUsername finds a user by username
func GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
  var user models.User
  err := database.Collection(usersCollection).FindOne(ctx, bson.M{"username": username}).Decode(&user)
  if err != nil {
    if errors.Is(err, mongo.ErrNoDocuments) {
      return nil, ErrUserNotFound
    }
    return nil, err
  }
  return &user, nil
}

// GetUserByID finds a user by ID
func GetUserByID(ctx context.Context, id primitive.ObjectID) (*models.User, error) {
  var user models.User
  err := database.Collection(usersCollection).FindOne(ctx, bson.M{"_id": id}).Decode(&user)
  if err != nil {
    if errors.Is(err, mongo.ErrNoDocuments) {
      return nil, ErrUserNotFound
    }
    return nil, err
  }
  return &user, nil
}

// GetAllUsers returns all users
func GetAllUsers(ctx context.Context) ([]models.User, error) {
  cursor, err := database.Collection(usersCollection).Find(ctx, bson.M{})
  if err != nil {
    return nil, err
  }
  defer cursor.Close(ctx)

  var users []models.User
  if err := cursor.All(ctx, &users); err != nil {
    return nil, err
  }

  if users == nil {
    users = []models.User{}
  }
  return users, nil
}

// CreateUser creates a new user
func CreateUser(ctx context.Context, input *models.UserCreate) (*models.User, error) {
  // Check if user already exists
  existing, _ := GetUserByUsername(ctx, input.Username)
  if existing != nil {
    return nil, ErrUserAlreadyExists
  }

  // Hash password
  hash, err := auth.HashPassword(input.Password)
  if err != nil {
    return nil, err
  }

  user := models.User{
    Username:     input.Username,
    Email:        input.Email,
    PasswordHash: hash,
    Disabled:     false,
    Scopes:       input.Scopes,
  }

  if user.Scopes == nil {
    user.Scopes = []string{}
  }

  result, err := database.Collection(usersCollection).InsertOne(ctx, user)
  if err != nil {
    return nil, err
  }

  user.ID = result.InsertedID.(primitive.ObjectID)
  return &user, nil
}

// UpdateUser updates a user
func UpdateUser(ctx context.Context, username string, input *models.UserUpdate) (*models.User, error) {
  update := bson.M{}

  if input.Email != nil {
    update["email"] = *input.Email
  }
  if input.Password != nil {
    hash, err := auth.HashPassword(*input.Password)
    if err != nil {
      return nil, err
    }
    update["password_hash"] = hash
  }
  if input.Disabled != nil {
    update["disabled"] = *input.Disabled
  }
  if input.Scopes != nil {
    update["scopes"] = input.Scopes
  }

  if len(update) == 0 {
    return GetUserByUsername(ctx, username)
  }

  result := database.Collection(usersCollection).FindOneAndUpdate(
    ctx,
    bson.M{"username": username},
    bson.M{"$set": update},
  )

  if result.Err() != nil {
    if errors.Is(result.Err(), mongo.ErrNoDocuments) {
      return nil, ErrUserNotFound
    }
    return nil, result.Err()
  }

  return GetUserByUsername(ctx, username)
}

// DeleteUser deletes a user by username
func DeleteUser(ctx context.Context, username string) error {
  result, err := database.Collection(usersCollection).DeleteOne(ctx, bson.M{"username": username})
  if err != nil {
    return err
  }
  if result.DeletedCount == 0 {
    return ErrUserNotFound
  }
  return nil
}

// AuthenticateUser verifies credentials and returns the user
func AuthenticateUser(ctx context.Context, username, password string) (*models.User, error) {
  user, err := GetUserByUsername(ctx, username)
  if err != nil {
    return nil, err
  }

  if !auth.VerifyPassword(password, user.PasswordHash) {
    return nil, ErrUserNotFound
  }

  return user, nil
}

// UserCount returns the number of users
func UserCount(ctx context.Context) (int64, error) {
  return database.Collection(usersCollection).CountDocuments(ctx, bson.M{})
}

// CreateAdminUser creates the default admin user if no users exist
func CreateAdminUser(ctx context.Context) error {
  count, err := UserCount(ctx)
  if err != nil {
    return err
  }

  if count > 0 {
    return nil
  }

  _, err = CreateUser(ctx, &models.UserCreate{
    Username: "admin",
    Password: "admin",
    Scopes:   []string{"admin"},
  })
  return err
}
