package middleware

import (
  "net/http"
  "strings"

  "github.com/Awerito/gofast/internal/auth"
  "github.com/Awerito/gofast/internal/database"
  "github.com/Awerito/gofast/internal/models"
  "github.com/gin-gonic/gin"
  "go.mongodb.org/mongo-driver/bson"
)

const (
  AuthUserKey   = "auth_user"
  AuthClaimsKey = "auth_claims"
)

// AuthRequired validates JWT token and sets user in context
func AuthRequired() gin.HandlerFunc {
  return func(c *gin.Context) {
    authHeader := c.GetHeader("Authorization")
    if authHeader == "" {
      c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
      return
    }

    parts := strings.SplitN(authHeader, " ", 2)
    if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
      c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header format"})
      return
    }

    claims, err := auth.ValidateToken(parts[1])
    if err != nil {
      c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
      return
    }

    // Fetch user from database to verify they still exist and aren't disabled
    var user models.User
    err = database.Collection("users").FindOne(c.Request.Context(), bson.M{"username": claims.Username}).Decode(&user)
    if err != nil {
      c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
      return
    }

    if user.Disabled {
      c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "user is disabled"})
      return
    }

    c.Set(AuthUserKey, &user)
    c.Set(AuthClaimsKey, claims)
    c.Next()
  }
}

// RequireScopes checks if the authenticated user has the required scopes
func RequireScopes(scopes ...string) gin.HandlerFunc {
  return func(c *gin.Context) {
    user, exists := c.Get(AuthUserKey)
    if !exists {
      c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
      return
    }

    authUser := user.(*models.User)

    // Check both token scopes (from claims) and user scopes (from DB)
    claims, _ := c.Get(AuthClaimsKey)
    tokenClaims := claims.(*auth.Claims)

    // User must have required scope in both token AND current user record
    for _, required := range scopes {
      if !auth.HasScope(tokenClaims.Scopes, required) {
        c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
          "error":          "insufficient token scope",
          "required_scope": required,
        })
        return
      }
      if !auth.HasScope(authUser.Scopes, required) {
        c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
          "error":          "insufficient user scope",
          "required_scope": required,
        })
        return
      }
    }

    c.Next()
  }
}

// GetAuthUser retrieves the authenticated user from context
func GetAuthUser(c *gin.Context) *models.User {
  user, exists := c.Get(AuthUserKey)
  if !exists {
    return nil
  }
  return user.(*models.User)
}
