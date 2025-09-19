package domain

type MenuItem struct {
	ID          string
	Title       string
	Description string
	Link        string
	Tags        []string
}
type AuditLog struct {
	ID          string
	UserID      *string
	Action      string
	QueryText   *string
	ResultCount int
	CreatedAt   string
}

type QueryStats struct {
	QueryText  string
	Count      int
	AvgResults float64
	LastUsed   string
}
