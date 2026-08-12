package middleware

import (
	"fmt"
	"strings"

	"job-application-api/config"
	"job-application-api/internal/model"
	"job-application-api/internal/response"
	"job-application-api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// Context keys for values stored in gin.Context.
// Using typed constants prevents key collisions and typos.
//
// Go concept: iota generates sequential integer constants within a const block.
// It resets to 0 at the start of each const block.
const (
	ContextKeyUserID   = "user_id"
	ContextKeyUserRole = "user_role"
)

// AuthRequired is a Gin middleware that validates JWT Bearer tokens.
//
// Request flow:
//   1. Extract "Authorization: Bearer <token>" header
//   2. Parse and verify the JWT signature
//   3. Check token expiry
//   4. Store user_id and user_role in gin.Context for downstream handlers
//
// If any step fails → 401 Unauthorized, request is aborted.
//
// Go concept: c.Abort() stops the middleware chain immediately.
// Without it, c.Next() would continue to the handler even after an error.
// This is equivalent to calling return in Express middleware without next().
func AuthRequired(cfg *config.AppConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Get the Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Unauthorized(c, "authorization header is required")
			c.Abort()
			return
		}

		// 2. Validate "Bearer <token>" format
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			response.Unauthorized(c, "authorization header format must be: Bearer <token>")
			c.Abort()
			return
		}
		tokenString := parts[1]

		// 3. Parse and verify the JWT
		claims := &service.JWTClaims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			// Verify the signing method is HMAC (HS256).
			// This check prevents algorithm confusion attacks where an attacker
			// sends a token signed with "none" or a public key.
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(cfg.JWTSecret), nil
		})

		if err != nil || !token.Valid {
			response.Unauthorized(c, "invalid or expired token")
			c.Abort()
			return
		}

		// 4. Store claims in context for use in handlers
		// c.Set() stores a key-value pair in the request context.
		// Handlers retrieve it with c.GetUint(), c.GetString(), etc.
		c.Set(ContextKeyUserID, claims.UserID)
		c.Set(ContextKeyUserRole, string(claims.Role))

		c.Next()
	}
}

// RequireRole returns a middleware that checks the authenticated user's role.
// Must be used AFTER AuthRequired — it assumes ContextKeyUserRole is already set.
//
// Usage in routes:
//   adminOnly := router.Group("/").Use(middleware.AuthRequired(cfg), middleware.RequireRole(model.RoleAdmin))
func RequireRole(roles ...model.UserRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get(ContextKeyUserRole)
		if !exists {
			response.Unauthorized(c, "authentication required")
			c.Abort()
			return
		}

		// Check if the user's role is in the allowed roles list
		roleStr := userRole.(string)
		for _, allowed := range roles {
			if roleStr == string(allowed) {
				c.Next()
				return
			}
		}

		response.Forbidden(c, "you do not have permission to perform this action")
		c.Abort()
	}
}

// GetUserID is a helper to safely extract the authenticated user's ID
// from gin.Context. Call this inside handlers that are behind AuthRequired.
func GetUserID(c *gin.Context) uint {
	id, _ := c.Get(ContextKeyUserID)
	if userID, ok := id.(uint); ok {
		return userID
	}
	return 0
}

// GetUserRole is a helper to safely extract the authenticated user's role.
func GetUserRole(c *gin.Context) string {
	role, _ := c.Get(ContextKeyUserRole)
	if r, ok := role.(string); ok {
		return r
	}
	return ""
}
