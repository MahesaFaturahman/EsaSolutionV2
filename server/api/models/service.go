package models

type Service struct {
    ID          string `json:"id"`
    Name        string `json:"name"`
    Description string `json:"description"`
    Price       float64 `json:"price"`
    CreatedAt   string `json:"created_at"`
    UpdatedAt   string `json:"updated_at"`
}