package main

import (
	"fmt"
	"net/http"
)

func tasksHandler (w http.ResponseWriter, r *http.Request) {

}

func main() {
	fmt.Println("Сервер начал работу")
	
	http.HandleFunc("/tasks", tasksHandler)

	if err := http.ListenAndServe(":9091", nil); err != nil {
		fmt.Println("Проблемы с подключением к серверу:",err)
		return
	}
}