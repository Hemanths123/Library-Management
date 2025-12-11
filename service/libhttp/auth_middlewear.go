package libhttp

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func jwtSecret() []byte {
	secret_key := "Starlord"
	return []byte(secret_key)
}

func AuthMiddlewear() gin.HandlerFunc {
	secret := jwtSecret()
	return func(context *gin.Context) {
		auth := context.GetHeader("Authorization")

		if auth == "" {
			context.JSON(http.StatusUnauthorized, gin.H{"error": "authorization header required"})
			return
		}

		parts := strings.Fields(auth)

		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			context.JSON(http.StatusUnauthorized, gin.H{"error": "authorization header format must be Bearer {token}"})
			return
		}

		tkn := parts[1]

		token, err := jwt.Parse(tkn, func(t *jwt.Token) (interface{}, error) {

			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method")
			}
			return secret, nil
		})

		if err != nil || !token.Valid {
			context.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			context.Abort()
			return
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			context.Set("claims", claims)
			if idv, ok := claims["id"]; ok {
				context.Set("user_id", idv)
			}
			if ev, ok := claims["email"]; ok {
				context.Set("email", ev)
			}
		}

		context.Next()
	}
}
