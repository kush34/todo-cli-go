package main

import (
	"todos/todos"
	"todos/storage"
	"todos/command"
)

func main() {
	todo := todos.Todos{}

	storage := storage.NewStorage[todos.Todos]("todos.json")
	storage.Load(&todo)

	cmdFlags := command.NewCmdFlags()
	cmdFlags.Execute(&todo)

	storage.Save(todo)
}
