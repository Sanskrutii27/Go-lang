package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	note "github.com/notes-taking/Note"
)

func main() {
	title, content := getNoteData()

	createdNote, err := note.NewNote(title, content)
	if err != nil {
		fmt.Println(err)
		return
	}

	createdNote.Display()
	err = createdNote.Save()
	if err != nil {
		fmt.Println(err)
		return
	}
}

func getNoteData() (string, string) {
	title := getUserInput("Note title:")
	content := getUserInput("Note content:")

	return title, content
}

func getUserInput(prompt string) string {
	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	text, err := reader.ReadString('\n')
	if err != nil {
		return ""
	}
	text = strings.TrimSuffix(text, "\n")
	text = strings.TrimSuffix(text, "\r")

	return text
}
