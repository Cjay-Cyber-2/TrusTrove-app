package db

import (
	"time"
)

type EventLog struct {
	ID               int64     `json:"id"`
	Ledger           uint32    `json:"ledger"`
	TransactionHash  string    `json:"transactionHash"`
	EventID          string    `json:"eventId"`
	ContractID       string    `json:"contractId"`
	NetworkPassphrase string   `json:"networkPassphrase"`
	EventType        string    `json:"eventType"`
	Payload          string    `json:"payload"`
	CreatedAt        time.Time `json:"createdAt"`
}

type WebhookSubscription struct {
	ID            string    `json:"id"`
	Owner         string    `json:"owner"`
	URL           string    `json:"url"`
	EventType     string    `json:"eventType"`
	Secret        string    `json:"secret"`
	Paused        bool      `json:"paused"`
	CreatedAt     time.Time `json:"createdAt"`
}
