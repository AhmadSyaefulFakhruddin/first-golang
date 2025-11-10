package note

import (
	"fmt"
	"note-app-backend/internal/utils"
	"strings"
)

type Note struct {
	Title string
	Text  string
	ID    int
}

var Notes = []*Note{}

func AddNoteService(n NoteData) {

	var newID int

	if len(Notes) == 0 {
		newID = 0
	} else {
		newlastIndex := len(Notes) - 1
		newID = Notes[newlastIndex].ID + 1
	}

	Notes = append(Notes, &Note{
		Title: n.Title,
		Text:  n.Text,
		ID:    newID,
	})
}

func DeleteNote(id int) (*Note, bool) {
	for i, n := range Notes {
		if n.ID == id {

			// 1. Simpan Note yang akan dihapus untuk dikembalikan
			deletedNote := n

			// 2. PERBAIKAN PENGHAPUSAN: Gunakan Notes[:i]
			Notes = append(Notes[:i], Notes[i+1:]...)

			// 3. Kembalikan Note yang dihapus dan status true
			return deletedNote, true
		}
	}

	// Jika loop selesai dan tidak ditemukan
	return nil, false
}

func FindNote(id int) (*Note, bool) {
	for _, n := range Notes {
		if id == n.ID {
			return n, true
		}
	}

	return nil, false
}

func EditNote(Note *Note, newTitle *string, newText *string) (*Note, error) {
	for _, n := range Notes {
		if n.ID == Note.ID {

			if newTitle != nil {
				if !utils.ValidateString(*newTitle) {
					return Note, fmt.Errorf("title must not be empty")
				}
				Note.Title = strings.TrimSpace(*newTitle)
				// Catatan: Jika newTitle dikirimkan tapi tidak lolos validasi (misal hanya spasi),
				// Anda mungkin ingin memberikan error di sini, bukan hanya dilewati.
			}

			if newText != nil {
				Note.Text = strings.TrimSpace(*newText)
			}
			return Note, nil
		}
	}

	return Note, fmt.Errorf("the ID of '%d' Not found", Note.ID)
}
