package auth

// Scopes defines all available permission scopes
var Scopes = map[string]string{
  "admin":       "Complete access to the API.",
  "user.me":     "The current user.",
  "user.all":    "All users.",
  "user.create": "Create a new user.",
  "user.update": "Update a user.",
  "user.delete": "Delete a user.",
}

// HasScope checks if a user has a specific scope
func HasScope(userScopes []string, required string) bool {
  for _, s := range userScopes {
    if s == "admin" || s == required {
      return true
    }
  }
  return false
}

// HasAnyScope checks if a user has any of the required scopes
func HasAnyScope(userScopes []string, required []string) bool {
  for _, r := range required {
    if HasScope(userScopes, r) {
      return true
    }
  }
  return false
}
