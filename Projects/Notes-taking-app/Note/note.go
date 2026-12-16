package note

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

type Note struct {
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func (n *Note) Display() {
	fmt.Println("Title:", n.Title)
	fmt.Println("Content:", n.Content)
	fmt.Println("Created At:", n.CreatedAt)
}

func (note *Note) Save() error {
	fileName := strings.ReplaceAll(note.Title, " ", "_")
	fileName = strings.ToLower(fileName) + ".json"

	json, err := json.Marshal(note)

	if err != nil {
		return errors.New("Failed to convert note to JSON.")
	}

	return os.WriteFile(fileName, json, 0644)
}

func NewNote(title, content string) (*Note, error) {
	if title == "" || content == "" {
		return &Note{}, errors.New("Invalid input.")
	}
	return &Note{
		Title:     title,
		Content:   content,
		CreatedAt: time.Now(),
	}, nil
}
