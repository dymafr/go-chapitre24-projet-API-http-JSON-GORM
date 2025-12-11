package main

import (
	"net/http"
	"strconv"
)

type TodoHandlers struct {
	todoStore *TodoStore
}

func NewTodoHandlers(todoStore *TodoStore) *TodoHandlers {
	return &TodoHandlers{
		todoStore: todoStore,
	}
}

func (t *TodoHandlers) CreateTodo(w http.ResponseWriter, r *http.Request) {
	var inputTodo TodoInput
	if err := ParseJson(w, r, &inputTodo); err != nil {
		WriteJson(w, http.StatusBadRequest, ApiResponse{Status: "error", Error: err.Error()})
		return
	}

	if err := ValidateTodoInput(inputTodo); err != nil {
		WriteJson(w, http.StatusBadRequest, ApiResponse{Status: "error", Error: err.Error()})
		return
	}

	todo, err := t.todoStore.Create(r.Context(), inputTodo)
	if err != nil {
		WriteJson(w, http.StatusBadRequest, ApiResponse{Status: "error", Error: err.Error()})
		return
	}
	WriteJson(w, 201, ApiResponse{Status: "ok", Data: todo})

	logger.Info("test input", "value", inputTodo)

}

func (t *TodoHandlers) GetTodos(w http.ResponseWriter, r *http.Request) {
	todos := t.todoStore.List(r.Context())
	WriteJson(w, 200, ApiResponse{Status: "ok", Data: todos})
}

func (t *TodoHandlers) GetTodo(w http.ResponseWriter, r *http.Request) {
	todoId := r.PathValue("id")
	id, err := strconv.Atoi(todoId)
	if err != nil || id <= 0 {
		WriteJson(w, http.StatusBadRequest, ApiResponse{Status: "error", Error: "Id non valide"})
		return
	}
	todo, ok := t.todoStore.Get(r.Context(), id)
	if ok == false {
		WriteJson(w, http.StatusNotFound, ApiResponse{Status: "error", Error: "Id non valide"})
		return
	}

	WriteJson(w, 200, ApiResponse{Status: "ok", Data: todo})
}

func (t *TodoHandlers) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	todoId := r.PathValue("id")
	id, err := strconv.Atoi(todoId)
	if err != nil || id <= 0 {
		WriteJson(w, http.StatusBadRequest, ApiResponse{Status: "error", Error: "Id non valide"})
		return
	}

	ok := t.todoStore.Delete(r.Context(), id)
	if ok == false {
		WriteJson(w, http.StatusNotFound, ApiResponse{Status: "error", Error: "Id non valide"})
		return
	}

	WriteJson(w, 200, ApiResponse{Status: "ok"})
}
