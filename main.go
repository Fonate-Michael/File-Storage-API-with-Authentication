package main

import (
	"app/db"
	"app/routes"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	fmt.Println("Welcome to my file storage api with auth added hehehe! fun project")
	db.ConnectTODB()
	uploadDir := os.Getenv("UPLOADS_DIR")
	log.Println("UPLOADS_DIR from .env:", uploadDir)
	if uploadDir == "" {
		log.Fatal("UPLOADS_DIR not set in .env")
	}
	err := os.MkdirAll(uploadDir, os.ModePerm)
	if err != nil {
		log.Fatal("Failed to create uploads directory:", err)
	}
	log.Println("Uploads directory created or already exists at:", uploadDir)
	router := gin.Default()
	routes.RegisteredRoutes(router)
	router.Run(":8000")
}
