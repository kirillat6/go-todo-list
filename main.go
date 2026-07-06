package main

import (
	"fmt"
	"restapi/http"
	"restapi/todo"
)

func main() {
	fmt.Println("Сервер начал работу")
	todoList := todo.NewList()
	httpHandlers := http.NewHttpHandlers(todoList)

	httpServer := http.NewHttpServer(httpHandlers)
	if err := httpServer.StartServer(); err != nil {
		fmt.Println("failed to start http server:",err)
	}
}