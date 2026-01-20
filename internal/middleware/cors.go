package middleware

import (
  "net/http"

  "github.com/Awerito/gofast/internal/config"
  "github.com/gin-gonic/gin"
)

// CORS returns a middleware that handles Cross-Origin Resource Sharing
func CORS() gin.HandlerFunc {
  return func(c *gin.Context) {
    origin := c.GetHeader("Origin")

    // Check if origin is allowed
    allowed := false
    for _, o := range config.C.CORSOrigins {
      if o == "*" || o == origin {
        allowed = true
        break
      }
    }

    if allowed && origin != "" {
      c.Header("Access-Control-Allow-Origin", origin)
      c.Header("Access-Control-Allow-Credentials", "true")
      c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
      c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")
      c.Header("Access-Control-Max-Age", "86400")
    }

    // Handle preflight requests
    if c.Request.Method == http.MethodOptions {
      c.AbortWithStatus(http.StatusNoContent)
      return
    }

    c.Next()
  }
}
