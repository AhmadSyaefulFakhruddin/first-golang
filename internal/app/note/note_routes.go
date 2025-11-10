package note

import "github.com/gin-gonic/gin"

func NotesRoutes(router *gin.Engine) {
	notesGroup := router.Group("/notes")

	{
		notesGroup.POST("", CreateNoteHandler)

		notesGroup.DELETE("/:id", DelateNoteHandler)

		notesGroup.GET("", GetNotes)

		notesGroup.PUT("/:id", EditNoteHandler)
	}
}
