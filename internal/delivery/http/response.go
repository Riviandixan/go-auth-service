package http

type ApiResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    interface{}    `json:"data,omitempty"`
	Error   interface{}    `json:"error,omitempty"`
}