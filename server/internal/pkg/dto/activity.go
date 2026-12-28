package dto

import (
	"time"

	"learnify/shared/agentapi"
)

type ActivityEvent struct {
	ID      uint64    `json:"id"`
	Attempt int       `json:"attempt"`
	At      time.Time `json:"at"`
	agentapi.Activity
}

type ActivityFeed struct {
	Interrupted bool            `json:"interrupted,omitempty"`
	More        bool            `json:"more"`
	Task        uint64          `json:"task"`
	Started     time.Time       `json:"started"`
	Status      string          `json:"status"`
	Cursor      uint64          `json:"cursor"`
	Events      []ActivityEvent `json:"events"`
}
