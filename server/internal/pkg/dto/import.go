package dto

import "time"

type ImportRecord struct {
	Expired   bool      `json:"expired"`
	ID        uint64    `json:"id"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	Total     int       `json:"total"`
	Success   int       `json:"success"`
	Failed    int       `json:"failed"`
	Error     string    `json:"error"`
	CreatedAt time.Time `json:"createdAt"`
}
