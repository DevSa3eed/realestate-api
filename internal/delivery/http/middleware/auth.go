package middleware

import (
	"errors"
	"net/http"
	"realestate-api/pkg/security"
	"realestate-api/pkg/utils"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	authorizationHeaderKey  = "authorization"
	authorizationTypeBearer = "bearer"
	AuthorizationPayloadKey = "authorization_payload"
)

// AuthMiddleware validates the authorization token
func AuthMiddleware(tokenMaker security.TokenMaker) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get authorization header
		authHeader := c.GetHeader(authorizationHeaderKey)
		if len(authHeader) == 0 {
			err := errors.New("authorization header is not provided")
			c.AbortWithStatusJSON(http.StatusUnauthorized, utils.ErrorResponse(err))
			return
		}

		// Parse header
		fields := strings.Fields(authHeader)
		if len(fields) < 2 {
			err := errors.New("invalid authorization header format")
			c.AbortWithStatusJSON(http.StatusUnauthorized, utils.ErrorResponse(err))
			return
		}

		// Check authorization type
		authType := strings.ToLower(fields[0])
		if authType != authorizationTypeBearer {
			err := errors.New("unsupported authorization type")
			c.AbortWithStatusJSON(http.StatusUnauthorized, utils.ErrorResponse(err))
			return
		}

		// Verify token
		accessToken := fields[1]
		payload, err := tokenMaker.VerifyToken(accessToken)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, utils.ErrorResponse(err))
			return
		}

		// Set payload in context
		c.Set(AuthorizationPayloadKey, payload)
		c.Next()
	}
}

// OptionalAuthMiddleware validates token if present but doesn't require it
func OptionalAuthMiddleware(tokenMaker security.TokenMaker) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader(authorizationHeaderKey)
		if len(authHeader) == 0 {
			c.Next()
			return
		}

		fields := strings.Fields(authHeader)
		if len(fields) >= 2 {
			authType := strings.ToLower(fields[0])
			if authType == authorizationTypeBearer {
				accessToken := fields[1]
				payload, err := tokenMaker.VerifyToken(accessToken)
				if err == nil {
					c.Set(AuthorizationPayloadKey, payload)
				}
			}
		}
		c.Next()
	}
}

// GetAuthPayload retrieves the auth payload from context
func GetAuthPayload(c *gin.Context) (*security.TokenPayload, error) {
	payload, exists := c.Get(AuthorizationPayloadKey)
	if !exists {
		return nil, errors.New("authorization payload not found")
	}

	tokenPayload, ok := payload.(*security.TokenPayload)
	if !ok {
		return nil, errors.New("invalid authorization payload type")
	}

	return tokenPayload, nil
}
