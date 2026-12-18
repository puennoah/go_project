package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type Todo struct {
	Title     string
	Completed bool
}

func main() {
	fmt.Println("My Todo List")

	var input string
	todos := []Todo{}
	var number int
	var err error
	scanner := bufio.NewScanner(os.Stdin)

	for { // This is menu
		fmt.Println("===== My Todo List =====")
		fmt.Println("")
		fmt.Println("1. View todos")
		fmt.Println("2. Add todo")
		fmt.Println("3. Delete todo")
		fmt.Println("4. Edit todo")
		fmt.Println("5. Exit")
		fmt.Println("")
		fmt.Println("Choose an option: ")

		if !scanner.Scan() {
			break
		}

		input = scanner.Text()

		if input == "" {
			continue
		} else {
			number, err = strconv.Atoi(input)
			if err != nil {
				fmt.Println("Try again with interger.")
				continue
			}

			if number < 1 || number > 5 {
				fmt.Println("Invalid option!")
				continue
			}
		}

		switch number {
		case 1: // View todos
			viewTodos(todos)

		case 2: // Add todo
			todos = addTodo(todos, scanner)
			viewTodos(todos)

		case 3: //Delete todo
			if !viewTodos(todos) {
				break
			}
			todos = deleteTodo(todos, scanner)
			viewTodos(todos)
		case 4: // Edit todo
			if !viewTodos(todos) {
				break
			}

			todos = editTodo(todos, scanner)
			viewTodos(todos)

		case 5:
			fmt.Println("Exit")
		}
		if number == 5 {
			break
		}

	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading input:", err)
	}

}

func viewTodos(todos []Todo) bool {
	if len(todos) < 1 {
		fmt.Println("You got no todo!")
		return false
	}
	fmt.Println("You have", len(todos), "todos")
	fmt.Println("Todos:")
	for i, todo := range todos {
		fmt.Println(i+1, todo.Title)
	}
	return true
}

func addTodo(todos []Todo, scanner *bufio.Scanner) []Todo {
	for {
		fmt.Println("Enter a todo: ")

		if !scanner.Scan() {
			break
		}

		input := scanner.Text()

		if input == "" {
			continue
		}
		if input == "done" {
			break
		}

		todos = append(todos, Todo{Title: input})

	}
	return todos

}

func deleteTodo(todos []Todo, scanner *bufio.Scanner) []Todo {
	for {
		fmt.Println("Which todo number do you want to delete?")

		if !scanner.Scan() {
			break
		}

		input := scanner.Text()
		if input == "" {
			continue
		} else {
			number, err := strconv.Atoi(input)
			if err != nil {
				fmt.Println("Try again with interger.")
				continue
			}

			if number < 1 || number > len(todos) {
				fmt.Println("Invalid todo number")
				continue
			}

			todos = append(todos[:(number-1)], todos[number:]...)
			break

		}
	}
	return todos
}

func editTodo(todos []Todo, scanner *bufio.Scanner) []Todo {
	for {
		fmt.Println("Which todo number do you want to edit?")
		var number int
		var err error
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()
		if input == "" {
			continue
		} else {
			number, err = strconv.Atoi(input)
			if err != nil {
				fmt.Println("Try again with interger.")
				continue
			}
			if number < 1 || number > len(todos) {
				fmt.Println("Invalid todo number")
				continue
			}
		}
		fmt.Println("Enter the new todo:")
		if !scanner.Scan() {
			break
		}
		input = scanner.Text()
		if input == "" {
			continue
		}
		todos[number-1].Title = input
		todos[number-1].Completed = false
		break
	}
	return todos
}
