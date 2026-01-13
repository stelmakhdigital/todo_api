package tasks

import (
	"fmt"
	"net/http"
	// "github.com/stelmakhdigital/todo_api/configs/logger/console"
)

func GetPostTasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		// console.Log.Error()
		http.Error(w, "Метод запрещен", http.StatusMethodNotAllowed)
		return
	}
	w.Write([]byte("Not Implement"))
}

func GetPutDeleteTasksIDHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPut && r.Method != http.MethodDelete {
		http.Error(w, "Метод запрещен", http.StatusMethodNotAllowed)
		return
	}
	taskID := r.PathValue("id")
	srt := fmt.Sprintf("Task ID: %v", taskID)
	w.Write([]byte(srt))
}
