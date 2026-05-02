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
		fmt.Fprintln(os.Stderr, USAGE)
		os.Exit(1)
	}
}
