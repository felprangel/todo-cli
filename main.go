package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"text/tabwriter"
)

const USAGE string = `Uso: todo <comando> [argumentos]

Comandos:
  add <tarefa>   Adiciona uma nova tarefa
  list           Lista todas as tarefas
  done <id>      Marca uma tarefa como concluída
  remove <id>    Remove uma tarefa`

type Todo struct {
	Id   int    `json:"id"`
	Task string `json:"task"`
	Done bool   `json:"done"`
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		printUsageAndExit()
	}

	switch args[0] {
	case "list":
		err := list()

		if err != nil {
			log.Fatalf("erro: %v", err)
		}

	case "add":
		if len(args) < 2 {
			printUsageAndExit()
		}

		err := add(args[1])

		if err != nil {
			log.Fatalf("erro: %v", err)
		}

	case "done":
		fmt.Println("TODO")

	case "remove":
		fmt.Println("TODO")

	default:
		printUsageAndExit()
	}
}

func printUsageAndExit() {
	fmt.Fprintln(os.Stderr, USAGE)
	os.Exit(1)
}

func readTodoFile() ([]byte, error) {
	data, err := os.ReadFile("todo.json")

	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("readFile: erro ao abrir arquivo: %w", err)
		}

		return nil, nil
	}

	return data, nil
}

func list() error {
	data, err := readTodoFile()

	if err != nil {
		return fmt.Errorf("list: erro ao abrir arquivo: %w", err)
	}

	if data == nil {
		fmt.Println("Sem tarefas por enquanto!")

		return nil
	}

	var todos []Todo

	err = json.Unmarshal(data, &todos)

	if err != nil {
		return fmt.Errorf("list: erro ao parsear json: %w", err)
	}

	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "ID\tTAREFA\tFEITO")

	for _, task := range todos {
		emoji := "⬜"

		if task.Done {
			emoji = "✅"
		}

		fmt.Fprintf(writer, "%d\t%s\t%s\n", task.Id, task.Task, emoji)
	}

	writer.Flush()

	return nil
}

func add(task string) error {
	data, err := readTodoFile()

	if err != nil {
		return fmt.Errorf("add: erro ao abrir arquivo: %w", err)

	}

	if data == nil {
		data = []byte("[]")
	}

	var todos []Todo

	err = json.Unmarshal(data, &todos)

	if err != nil {
		return fmt.Errorf("add: erro ao parsear json: %w", err)
	}

	taskId := 1
	lastIndex := len(todos) - 1

	if lastIndex >= 0 {
		lastTask := todos[lastIndex]
		taskId = lastTask.Id + 1
	}

	newTask := Todo{Id: taskId, Task: task, Done: false}
	todos = append(todos, newTask)

	newData, err := json.Marshal(todos)

	if err != nil {
		return fmt.Errorf("add: erro json encode: %w", err)
	}

	err = os.WriteFile("todo.json", newData, 0644)

	if err != nil {
		return fmt.Errorf("add: erro ao salvar arquivo: %w", err)
	}

	return nil
}
