package middlewares

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	User_id int `json:"user_id"`
	jwt.RegisteredClaims
}

var jwtKey = []byte("my_secret_key")

func AuthMiddleWare() gin.HandlerFunc {
	return func(context *gin.Context) {
		authHeader := context.GetHeader("Authorization")

		if authHeader == "" {
			context.IndentedJSON(http.StatusUnauthorized, gin.H{"message": "No header so Unauthorized access ma boi"})
			return
		}
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		claims := &Claims{}

		token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
			return jwtKey, nil
		})

		if err != nil || !token.Valid {
			context.IndentedJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or Expired Token!"})
			return
		}

		context.Set("user_id", claims.User_id)
		context.Next()
	}
}
