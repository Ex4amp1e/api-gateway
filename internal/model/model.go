package model

import "github.com/google/uuid"

type User struct {
	Id   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type Permissions struct {
	CanRead bool `json:"canRead"`
}

type VectorContext struct {
	Summary string `json:"summary"`
}

type ChatSummaryResponse struct {
	User        User           `json:"user"`
	Permissions Permissions    `json:"permissions"`
	Vector      *VectorContext `json:"vectorContext,omitempty"`
}
