package handlers

import (
	"app/db"
	"app/models"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func UploadFile(context *gin.Context) {
	file, err := context.FormFile("file")
	userId := context.MustGet("user_id").(int)

	if err != nil {
		context.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Please Upload a file"})
		return
	}
	originalName := filepath.Base(file.Filename)
	id := uuid.New().String()
	ext := filepath.Ext(file.Filename)
	savedName := id + ext
	savedPath := filepath.Join(os.Getenv("UPLOADS_DIR"), savedName)

	err = context.SaveUploadedFile(file, savedPath)

	if err != nil {
		context.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Failed to save the file"})
		return
	}

	_, err = db.DB.Exec("INSERT INTO meta_data (id, user_id, filename, filepath, date_created) VALUES ($1, $2, $3, $4, $5)", id, userId, originalName, savedPath, time.Now())

	if err != nil {
		context.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Failed to save the file"})
		return
	}

	context.IndentedJSON(http.StatusOK, gin.H{"message": "File uploaded successfully"})

}

func ListFiles(context *gin.Context) {
	userId := context.MustGet("user_id").(int)

	row, err := db.DB.Query("SELECT * FROM meta_data WHERE user_id = $1", userId)

	if err != nil {
		context.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Failed to list files"})
		return
	}

	defer row.Close()

	var files []models.File

	for row.Next() {
		var file models.File
		err := row.Scan(&file.Id, &file.User_id, &file.Filename, &file.Filepath, &file.Date_created)

		if err != nil {
			context.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Failed to list files"})
			return
		}

		files = append(files, file)
	}

	context.IndentedJSON(http.StatusOK, gin.H{"files": files})

}

func DownloadFile(context *gin.Context) {
	userId := context.MustGet("user_id").(int)
	id := context.Param("id")

	var filename, filepath string

	err := db.DB.QueryRow("SELECT filename, filepath FROM meta_data WHERE id = $1 AND user_id = $2", id, userId).Scan(&filename, &filepath)

	if err != nil {
		context.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Failed to download file"})
		return
	}

	context.File(filepath)

}

func DeleteFile(context *gin.Context) {
	userID := context.MustGet("user_id").(int)
	id := context.Param("id")

	var filepath string

	err := db.DB.QueryRow("SELECT filepath FROM meta_data WHERE id = $1 AND user_id = $2", id, userID).Scan(&filepath)

	if err != nil {
		context.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Failed to find file"})
		return
	}

	os.Remove(filepath)

	_, err = db.DB.Exec("DELETE FROM meta_data WHERE id = $1 AND user_id = $2", id, userID)

	if err != nil {
		context.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Failed to delete file"})
		return
	}

	context.IndentedJSON(http.StatusOK, gin.H{"message": "File deleted successfully"})

}
