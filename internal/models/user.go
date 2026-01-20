package models

import "go.mongodb.org/mongo-driver/bson/primitive"

// User is the main model for DB and responses
type User struct {
  ID           primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
  Username     string             `bson:"username" json:"username"`
  Email        string             `bson:"email,omitempty" json:"email,omitempty"`
  PasswordHash string             `bson:"password_hash" json:"-"`
  Disabled     bool               `bson:"disabled" json:"disabled"`
  Scopes       []string           `bson:"scopes" json:"scopes"`
}

// UserCreate is used for user creation input
type UserCreate struct {
  Username string   `json:"username" binding:"required"`
  Email    string   `json:"email,omitempty"`
  Password string   `json:"password" binding:"required,min=4"`
  Scopes   []string `json:"scopes"`
}

// UserUpdate is used for partial updates
type UserUpdate struct {
  Email    *string  `json:"email,omitempty"`
  Password *string  `json:"password,omitempty"`
  Disabled *bool    `json:"disabled,omitempty"`
  Scopes   []string `json:"scopes,omitempty"`
}

// LoginRequest is used for login input
type LoginRequest struct {
  Username string `json:"username" binding:"required"`
  Password string `json:"password" binding:"required"`
}

// TokenResponse is returned after successful login
type TokenResponse struct {
  AccessToken string `json:"access_token"`
  TokenType   string `json:"token_type"`
}
