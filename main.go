package main

import (
	"fmt"
	"os"
)

const USAGE string = `Uso: todo <comando> [argumentos]

Comandos:
  add <tarefa>   Adiciona uma nova tarefa
  list           Lista todas as tarefas
  done <id>      Marca uma tarefa como concluída
  remove <id>    Remove uma tarefa`

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		printUsageAndExit()
	}

	switch args[0] {
	case "list":
		fmt.Println("TODO")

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
