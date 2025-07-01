package domain

import "time"

type Employee struct {
	ID        int64     `json:"id"`
	TGName    string    `json:"tg_name"`
	TGID      int64     `json:"tg_id"`
	CreatedAt time.Time `json:"created_at"`
	IsBlocked bool      `json:"is_blocked"`
}
type EmployeeRequest struct {
	ID         int64     `json:"id"`
	EmployeeID int64     `json:"employee_id"`
	CreatedAt  time.Time `json:"created_at"`
	Status     string    `json:"status"`
}
