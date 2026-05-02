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
		fmt.Println("TODO")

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

func list() error {
	data, err := os.ReadFile("todo.json")

	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("list: erro ao abrir arquivo: %w", err)
		}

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
