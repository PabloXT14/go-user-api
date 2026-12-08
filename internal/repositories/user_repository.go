package repositories

import (
	"sync"

	"github.com/google/uuid"
	"github.com/pabloxt14/go-user-api/internal/models"
)

type UserRepository struct {
	data map[uuid.UUID]models.User
	mu   sync.RWMutex // Mutex to protect concurrent access to the data map, // allowing multiple readers but only one writer at a time.
}

func NewUserRepository() *UserRepository {
	return &UserRepository{
		data: make(map[uuid.UUID]models.User),
	}
}

func (r *UserRepository) GetAll() []models.User {
	r.mu.RLock()         // Acquire a read lock to allow concurrent reads while preventing writes.
	defer r.mu.RUnlock() // Release the read lock when the function returns.

	users := make([]models.User, 0, len(r.data)) // remembering make(type, length, capacity)

	for _, user := range r.data {
		users = append(users, user)
	}

	return users
}

func (r *UserRepository) GetByID(id uuid.UUID) (models.User, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.data[id]

	return user, exists
}

func (r *UserRepository) Add(user models.User) models.User {
	r.mu.Lock()         // Acquire a write lock to prevent concurrent writes and reads while modifying the data map.
	defer r.mu.Unlock() // Release the write lock when the function returns.

	user.ID = uuid.New() // Generate a new UUID for the user.

	r.data[user.ID] = user

	return user
}

func (r *UserRepository) Update(id uuid.UUID, updatedUser models.User) (models.User, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, exists := r.data[id]

	if !exists {
		return models.User{}, false
	}

	updatedUser.ID = id
	r.data[id] = updatedUser

	return updatedUser, true
}

func (r *UserRepository) Delete(id uuid.UUID) (models.User, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, exists := r.data[id]

	if !exists {
		return models.User{}, false
	}

	delete(r.data, id)

	return user, true
}
