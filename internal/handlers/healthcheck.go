package handlers

import (
  "net/http"

  "github.com/Awerito/gofast/internal/config"
  "github.com/gin-gonic/gin"
)

// HealthcheckResponse represents the health check response
type HealthcheckResponse struct {
  Status  string `json:"status" example:"ok"`
  Version string `json:"version" example:"v1.0.0"`
  Env     string `json:"env" example:"dev"`
}

// Healthcheck godoc
// @Summary Health check endpoint
// @Description Returns the API status, version, and environment
// @Tags Health
// @Produce json
// @Success 200 {object} HealthcheckResponse
// @Router / [get]
func Healthcheck(c *gin.Context) {
  c.JSON(http.StatusOK, HealthcheckResponse{
    Status:  "ok",
    Version: config.C.APIVersion,
    Env:     config.C.Env,
  })
}
