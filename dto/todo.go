package dto

type CreateTodoRequest struct {
	Task string `json:"task"`
}

type UpdateTodoRequest struct {
	Task      string `json:"task"`
	Completed bool   `json:"is_completed"`
}

type TodoResponse struct {
	ID        int    `json:"id"`
	Task      string `json:"task"`
	Completed bool   `json:"is_completed"`
}
