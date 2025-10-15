package controllers

import (
	"app/db"
	"app/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var jwtKey = []byte("my_secret_key")

type Claims struct {
	UserId int `json:"user_id"`
	jwt.RegisteredClaims
}

func Register(context *gin.Context) {
	var req models.User

	err := context.BindJSON(&req)

	if err != nil {
		context.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Failed to bind json ma boi hehehe"})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

	if err != nil {
		context.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Failed to hash password"})
		return
	}

	_, err = db.DB.Exec("INSERT INTO users(first_name, last_name, username, email, password) VALUES($1, $2, $3, $4, $5)", req.First_name, req.Last_name, req.Username, req.Email, hashedPassword)

	if err != nil {
		context.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Failed to register user"})
		return
	}

	context.IndentedJSON(http.StatusOK, gin.H{"message": "User registered successfully"})

}

func Login(context *gin.Context) {
	var req models.User

	err := context.BindJSON(&req)

	if err != nil {
		context.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Failed to bind json ma boi hehehe"})
		return
	}
	var user models.User
	err = db.DB.QueryRow("SELECT * FROM users WHERE email = $1", req.Email).Scan(&user.Id, &user.First_name, &user.Last_name, &user.Username, &user.Email, &user.Password)

	if err != nil {
		context.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Failed to login user"})
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))

	if err != nil {
		context.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Failed to login user"})
		return
	}

	expiration := time.Now().Add(1 * time.Hour)

	claims := &Claims{
		UserId: user.Id,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiration),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(jwtKey)

	if err != nil {
		context.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Failed to login user"})
		return
	}

	context.IndentedJSON(http.StatusOK, gin.H{"message": "User logged in successfully", "token": tokenString})

}
