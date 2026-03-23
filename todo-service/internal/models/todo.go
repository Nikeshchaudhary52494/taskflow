package models

type Todo struct {
	ID    int    `json:"id" db:"id"`
	Title string `json:"title" binding:"required" db:"title"`
	Done  bool   `json:"done" db:"done"`
}

type TodoFilter struct {
	Done  *bool `form:"done"`
	Page  int   `form:"page,default=1"`
	Limit int   `form:"limit,default=10"`
}

type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	TotalCount int         `json:"total_count"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
}
