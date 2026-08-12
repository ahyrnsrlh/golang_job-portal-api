package repository

import (
	"errors"
	"job-application-api/internal/model"

	"gorm.io/gorm"
)

// UserRepository defines the contract (interface) for user database operations.
//
// Go concept: An interface in Go is a set of method signatures. Any struct
// that implements ALL methods of the interface automatically satisfies it —
// there is no "implements" keyword (this is called structural typing or
// duck typing).
//
// Why define an interface here?
// 1. The Service layer depends on UserRepository (the interface), not
//    userRepository (the concrete struct). This decouples layers.
// 2. In tests, you can create a mock that implements this interface
//    without touching the real database.
//
// Laravel equivalent: Repository pattern with a contract interface
// (App\Contracts\Repositories\UserRepositoryInterface).
type UserRepository interface {
	FindByEmail(email string) (*model.User, error)
	FindByID(id uint) (*model.User, error)
	Create(user *model.User) error
	EmailExists(email string) (bool, error)
}

// userRepository is the concrete implementation of UserRepository.
// It holds a *gorm.DB dependency injected via the constructor.
//
// Note: lowercase = package-private. External packages only interact with
// the UserRepository interface, never this struct directly.
type userRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new userRepository.
// Returns the interface type (UserRepository), not the concrete type (*userRepository).
// This enforces that callers program against the interface, not the implementation.
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

// FindByEmail retrieves a user by their email address.
// Returns (nil, nil) if not found — callers must check for nil.
//
// Go concept: gorm.ErrRecordNotFound is GORM's sentinel error for "no rows".
// We use errors.Is() to check for it, similar to how you'd check
// instanceof in PHP or compare error codes in JavaScript.
func (r *userRepository) FindByEmail(email string) (*model.User, error) {
	var user model.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // not found is not an error, caller decides what to do
		}
		return nil, err
	}
	return &user, nil
}

// FindByID retrieves a user by their primary key.
func (r *userRepository) FindByID(id uint) (*model.User, error) {
	var user model.User
	err := r.db.First(&user, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// Create inserts a new user record into the database.
// GORM will populate user.ID, user.CreatedAt, user.UpdatedAt after creation.
func (r *userRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

// EmailExists efficiently checks if an email is already taken
// without loading the entire user record.
func (r *userRepository) EmailExists(email string) (bool, error) {
	var count int64
	err := r.db.Model(&model.User{}).Where("email = ?", email).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
