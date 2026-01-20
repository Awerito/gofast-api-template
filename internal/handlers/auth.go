package handlers

import (
  "errors"
  "net/http"

  "github.com/Awerito/gofast/internal/auth"
  "github.com/Awerito/gofast/internal/middleware"
  "github.com/Awerito/gofast/internal/models"
  "github.com/Awerito/gofast/internal/repository"
  "github.com/gin-gonic/gin"
)

// Login godoc
// @Summary Login to get access token
// @Description Authenticate with username and password to receive a JWT token
// @Tags Authentication
// @Accept application/x-www-form-urlencoded
// @Produce json
// @Param username formData string true "Username"
// @Param password formData string true "Password"
// @Success 200 {object} models.TokenResponse
// @Failure 401 {object} ErrorResponse
// @Router /token [post]
func Login(c *gin.Context) {
  username := c.PostForm("username")
  password := c.PostForm("password")

  if username == "" || password == "" {
    c.JSON(http.StatusBadRequest, ErrorResponse{Error: "username and password required"})
    return
  }

  user, err := repository.AuthenticateUser(c.Request.Context(), username, password)
  if err != nil {
    c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "invalid credentials"})
    return
  }

  if user.Disabled {
    c.JSON(http.StatusForbidden, ErrorResponse{Error: "user is disabled"})
    return
  }

  token, err := auth.GenerateToken(user.Username, user.Scopes)
  if err != nil {
    c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to generate token"})
    return
  }

  c.JSON(http.StatusOK, models.TokenResponse{
    AccessToken: token,
    TokenType:   "bearer",
  })
}

// CreateUser godoc
// @Summary Create a new user
// @Description Create a new user (requires user.create scope)
// @Tags Users
// @Accept json
// @Produce json
// @Param request body models.UserCreate true "User data"
// @Success 201 {object} models.User
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Security OAuth2Password
// @Router /user/ [post]
func CreateUser(c *gin.Context) {
  var req models.UserCreate
  if err := c.ShouldBindJSON(&req); err != nil {
    c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
    return
  }

  user, err := repository.CreateUser(c.Request.Context(), &req)
  if err != nil {
    if errors.Is(err, repository.ErrUserAlreadyExists) {
      c.JSON(http.StatusConflict, ErrorResponse{Error: "user already exists"})
      return
    }
    c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
    return
  }

  c.JSON(http.StatusCreated, user)
}

// GetUser godoc
// @Summary Get a user by username
// @Description Get user details (requires user.me scope)
// @Tags Users
// @Produce json
// @Param name path string true "Username"
// @Success 200 {object} models.User
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Security OAuth2Password
// @Router /user/{name} [get]
func GetUser(c *gin.Context) {
  username := c.Param("name")

  // Check if user is trying to access their own data or has user.all scope
  authUser := middleware.GetAuthUser(c)
  if authUser.Username != username && !auth.HasScope(authUser.Scopes, "user.all") {
    c.JSON(http.StatusForbidden, ErrorResponse{Error: "cannot access other user's data"})
    return
  }

  user, err := repository.GetUserByUsername(c.Request.Context(), username)
  if err != nil {
    if errors.Is(err, repository.ErrUserNotFound) {
      c.JSON(http.StatusNotFound, ErrorResponse{Error: "user not found"})
      return
    }
    c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
    return
  }

  c.JSON(http.StatusOK, user)
}

// UpdateUser godoc
// @Summary Update a user
// @Description Update user details (requires user.update scope)
// @Tags Users
// @Accept json
// @Produce json
// @Param name path string true "Username"
// @Param request body models.UserUpdate true "Fields to update"
// @Success 200 {object} models.User
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Security OAuth2Password
// @Router /user/{name} [put]
func UpdateUser(c *gin.Context) {
  username := c.Param("name")

  var req models.UserUpdate
  if err := c.ShouldBindJSON(&req); err != nil {
    c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
    return
  }

  user, err := repository.UpdateUser(c.Request.Context(), username, &req)
  if err != nil {
    if errors.Is(err, repository.ErrUserNotFound) {
      c.JSON(http.StatusNotFound, ErrorResponse{Error: "user not found"})
      return
    }
    c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
    return
  }

  c.JSON(http.StatusOK, user)
}

// DeleteUser godoc
// @Summary Delete a user
// @Description Delete a user (requires user.delete scope)
// @Tags Users
// @Param name path string true "Username"
// @Success 204 "No Content"
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Security OAuth2Password
// @Router /user/{name} [delete]
func DeleteUser(c *gin.Context) {
  username := c.Param("name")

  if err := repository.DeleteUser(c.Request.Context(), username); err != nil {
    if errors.Is(err, repository.ErrUserNotFound) {
      c.JSON(http.StatusNotFound, ErrorResponse{Error: "user not found"})
      return
    }
    c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
    return
  }

  c.Status(http.StatusNoContent)
}

// ListUsers godoc
// @Summary List all users
// @Description Get all users (requires user.all scope)
// @Tags Users
// @Produce json
// @Success 200 {array} models.User
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Security OAuth2Password
// @Router /users/ [get]
func ListUsers(c *gin.Context) {
  users, err := repository.GetAllUsers(c.Request.Context())
  if err != nil {
    c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
    return
  }

  c.JSON(http.StatusOK, users)
}

// ErrorResponse represents an error response
type ErrorResponse struct {
  Error string `json:"error" example:"error message"`
}
