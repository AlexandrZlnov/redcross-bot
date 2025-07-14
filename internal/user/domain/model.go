package domain

import "time"

type Employee struct {
	ID        int64     `json:"id"`
	TGName    string    `json:"tg_name"`
	TGID      int64     `json:"tg_id"`
	IsBlocked bool      `json:"is_blocked"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
type EmployeeRequest struct {
	ID          int64     `json:"id"`
	TGID        int64     `json:"tg_id"`
	TGName      string    `json:"tg_name"`
	RequestInfo string    `json:"request_info"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
