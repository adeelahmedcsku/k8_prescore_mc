package models

import "time"

type APIResponse struct {
	ID           int64     `json:"id"`
	Response     string    `json:"response"`
	ResponseTime time.Time `json:"response_time"`
	ConfigURL    string    `json:"config_url"`
}
