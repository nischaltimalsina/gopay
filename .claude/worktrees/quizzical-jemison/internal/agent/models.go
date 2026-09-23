package agent

import "time"

type Agent struct {
	ID             int64     `json:"id"`
	Name           string    `json:"name"`
	Location       string    `json:"location"`
	Status         string    `json:"status"`
	FloatAccountID *int64    `json:"float_account_id,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type CreateAgentRequest struct {
	Name     string `json:"name"`
	Location string `json:"location"`
}

type UpdateAgentRequest struct {
	Name     *string `json:"name,omitempty"`
	Location *string `json:"location,omitempty"`
	Status   *string `json:"status,omitempty"`
}
