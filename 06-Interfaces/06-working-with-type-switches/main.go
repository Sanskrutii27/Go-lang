package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"example.com/note/note"
	"example.com/note/todo"
)

type saver interface {
	Save() error
}

type displayer interface {
	Display()
}

type outputtable interface {
	displayer
	saver
}

func main() {
	printSomething("Hello, World!")
	printSomething(42)
	printSomething(true)

	title, content := getNoteData()
	todoText := getUserInput("Todo text: ")

	todo, err := todo.New(todoText)

	if err != nil {
		fmt.Println(err)
		return
	}

	userNote, err := note.New(title, content)

	if err != nil {
		fmt.Println(err)
		return
	}

	err = outputData(todo)

	if err != nil {
		return
	}

	err = outputData(userNote)

	if err != nil {
		return
	}
}

/* An interface that can hold any value */
func printSomething(value interface{}) {
	switch value.(type) {
	case string:
		fmt.Println("The value is a string.", value)
	case int:
		fmt.Println("The value is an integer.", value)
	case bool:
		fmt.Println("The value is a boolean.", value)
	default:
		fmt.Println("The value is of an unknown type.", value)
	}
}

// outputData saves the data to a file and displays it to the user.
func outputData(data outputtable) error {
	err := data.Save()

	if err != nil {
		fmt.Println("Saving the file failed.")
		return err
	}
	fmt.Println("Saving the file succeeded!")
	data.Display()
	return nil
}

func getNoteData() (string, string) {
	title := getUserInput("Note title:")
	content := getUserInput("Note content:")

	return title, content
}

func getUserInput(prompt string) string {
	fmt.Printf("%v ", prompt)

	reader := bufio.NewReader(os.Stdin)

	text, err := reader.ReadString('\n')

	if err != nil {
		return ""
	}

	text = strings.TrimSuffix(text, "\n")
	text = strings.TrimSuffix(text, "\r")

	return text
}
