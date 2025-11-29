package analytics

import (
	"time"

	"github.com/google/uuid"
)

type Visit struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UrlID     uuid.UUID `gorm:"type:uuid;not null;index" json:"url_id"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
	Referer   string    `json:"referer"`
	CreatedAt time.Time `json:"created_at"`
}
