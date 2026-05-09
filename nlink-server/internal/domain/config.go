package domain

import (
	"database/sql"
	"time"
)

// ServerConfig represents a server configuration entry in the nl_server_config table.
type ServerConfig struct {
	ID          int64          `json:"id"`
	ConfigKey   string         `json:"config_key"`
	ConfigValue string         `json:"config_value"`
	Description sql.NullString `json:"description"`
	UpdatedAt   time.Time      `json:"updated_at"`
}
