package note

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type NoteData struct {
	Title string `json:"title" binding:"required"`
	Text  string `json:"text"`
}

type NoteDataEdit struct {
	Title *string `json:"title"`
	Text  *string `json:"text"`
}

func CreateNoteHandler(c *gin.Context) {
	var input NoteData // Deklarasikan struct yang akan menerima data

	// --- PENGGUNAAN UTAMA DI SINI ---
	// c.ShouldBindJSON() secara otomatis memeriksa tag 'binding:"required"'
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Validasi gagal. Pastikan field 'title' terisi.",
			"details": err.Error(),
		})
		return
	}

	AddNoteService(input)

	c.JSON(http.StatusCreated, gin.H{"message": "OK"})
}

func GetNotes(c *gin.Context) {
	c.JSON(http.StatusOK, Notes)
}

func DelateNoteHandler(c *gin.Context) {
	id, err := GetIdByParams(c)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	note, succcess := DeleteNote(id)

	if succcess {
		c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("success to delete the node %s", note.Title)})
	} else {
		c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("ID '%d' not found", id)})
	}

}

func EditNoteHandler(c *gin.Context) {
	id, err := GetIdByParams(c)
	var input NoteDataEdit // Deklarasikan struct yang akan menerima data

	// --- PENGGUNAAN UTAMA DI SINI ---
	// c.ShouldBindJSON() secara otomatis memeriksa tag 'binding:"required"'
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Validasi gagal. Pastikan field 'title' terisi.",
			"details": err.Error(),
		})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	note, success := FindNote(id)

	if !success {
		c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("The note with id '%d', Not found", id)})
		return
	}
	noteEdited, err := EditNote(note, input.Title, input.Text)

	if err == nil {
		c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("success to edit the node %s", noteEdited.Title)})
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
}
