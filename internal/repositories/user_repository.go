package repositories

import (
	"sync"

	"github.com/google/uuid"
	"github.com/pabloxt14/go-user-api/internal/models"
)

type UserRepository struct {
	data map[uuid.UUID]models.User
	mu   sync.RWMutex
}
