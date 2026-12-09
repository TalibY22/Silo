package middleware

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"edr/Server/models"

	"github.com/gin-gonic/gin"
)

var jwtSecret = getEnvOrDefault("SILO_JWT_SECRET", "silo-edr-dev-secret-change-in-prod")

func getEnvOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

type jwtClaims struct {
	Sub string `json:"sub"`
	Exp int64  `json:"exp"`
}

// GenerateToken creates a signed HS256 JWT valid for 24 hours.
func GenerateToken(username string) (string, error) {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	claims := jwtClaims{
		Sub: username,
		Exp: time.Now().Add(24 * time.Hour).Unix(),
	}
	claimsBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(claimsBytes)
	signingInput := header + "." + payload

	mac := hmac.New(sha256.New, []byte(jwtSecret))
	mac.Write([]byte(signingInput))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return signingInput + "." + sig, nil
}

// ValidateToken verifies signature and expiration of a JWT.
func ValidateToken(token string) (*jwtClaims, bool) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, false
	}

	signingInput := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, []byte(jwtSecret))
	mac.Write([]byte(signingInput))
	expectedSig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(parts[2]), []byte(expectedSig)) {
		return nil, false
	}

	claimsBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, false
	}
	var claims jwtClaims
	if err := json.Unmarshal(claimsBytes, &claims); err != nil {
		return nil, false
	}
	if time.Now().Unix() > claims.Exp {
		return nil, false
	}
	return &claims, true
}

// RequireAuth protects dashboard API routes with Bearer JWT (also accepts ?token= for SSE EventSource).
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := ""
		authHeader := c.GetHeader("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			token = strings.TrimPrefix(authHeader, "Bearer ")
		} else if qToken := c.Query("token"); qToken != "" {
			token = qToken
		}

		claims, ok := ValidateToken(token)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: valid Bearer token required"})
			return
		}
		c.Set("user", claims.Sub)
		c.Next()
	}
}

// ValidateAgentKey checks X-Agent-Key if the agent has a key configured in the DB.
func ValidateAgentKey() gin.HandlerFunc {
	return func(c *gin.Context) {
		agentKey := c.GetHeader("X-Agent-Key")
		if agentKey == "" {
			agentKey = c.Query("api_key")
		}

		agentID := c.Query("agent_id")
		if agentID != "" {
			var agent models.Agent
			if err := models.DB.Where("id = ?", agentID).First(&agent).Error; err == nil {
				if agent.ApiKey != "" && agentKey != "" && agent.ApiKey != agentKey {
					c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid agent API key"})
					return
				}
			}
		}
		c.Next()
	}
}

// GenerateAPIKey creates a random 32-char hex token for an enrolled agent.
func GenerateAPIKey() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "silo-fallback-key"
	}
	return hex.EncodeToString(b)
}
