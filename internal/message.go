package internal

import (
	"time"

	"github.com/google/uuid"
)

type Message struct {
	ID        uuid.UUID
	Payload   []byte
	CreatedAt time.Time
}
