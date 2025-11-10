package main

import (
	"note-app-backend/internal/app/note"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	note.NotesRoutes(router)
	router.Run() // listens on 0.0.0.0:8080 by default
}
