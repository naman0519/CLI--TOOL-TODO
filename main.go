package main

import (
	"bufio"   // For reading from the file line by line
	"fmt"     // For formatted I/O
	"os"      // For file operations and command-line arguments
	"strings" // For manipulating strings
)

const fileName = "todos.txt"

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go [add|list] [todo text]")
		return
	}

	command := os.Args[1] // The first argument is the command (add or list)

	switch command { // Check the command and execute the corresponding function
	case "add": // If the command is "add", we expect a todo item to be provided
		if len(os.Args) < 3 { // Check if a todo item is provided
			fmt.Println("Please provide a todo item")
			return
		}
		todo := strings.Join(os.Args[2:], " ") // Join the rest of the arguments to form the todo item
		addTodo(todo)                          // Call the function to add the todo item
	case "list":
		listTodos()
	default:
		fmt.Println("Unknown command:", command)
	}
}

func addTodo(todo string) { // Function to add a todo item to the file
	file, err := os.OpenFile(fileName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644) // Open the file in append mode, create it if it doesn't exist, and set permissions, 0644 → file permissions (read/write owner, read others)
	if err != nil {                                                               // Handle any errors that occur while opening the file
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close() // Ensure the file is closed after we're done

	_, err = file.WriteString(todo + "\n")
	if err != nil {
		fmt.Println("Error writing to file:", err)
		return
	}

	fmt.Println(" Todo added:", todo)
}

func listTodos() {
	file, err := os.Open(fileName) // Open the file for reading
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("No todos yet! Add one using: go run main.go add \"Your task\"")
			return // If the file does not exist, inform the user and exit
		}
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file) // Create a scanner to read the file line by line
	i := 1                            // Initialize a counter for numbering the todos
	for scanner.Scan() {
		fmt.Printf("%d. %s\n", i, scanner.Text())
		i++
	}
	if i == 1 {
		fmt.Println("No todos found!")
	}
}
