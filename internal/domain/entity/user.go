package entity

import (
	"time"

	"github.com/google/uuid"
)

// User represents a user entity in the domain layer
type User struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Email     string    `json:"email" gorm:"uniqueIndex;not null"`
	Name      string    `json:"name" gorm:"not null"`
	Password  string    `json:"-" gorm:"not null"` // never expose password in JSON
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// UserAggregate represents the user aggregate root
type UserAggregate struct {
	*User
	// Add additional domain logic and state here
	domainEvents []interface{}
}

// NewUser creates a new user entity
func NewUser(email, name, password string) (*User, error) {
	// Validate basic requirements
	if email == "" {
		return nil, ErrEmailRequired
	}
	if name == "" {
		return nil, ErrNameRequired
	}
	if password == "" {
		return nil, ErrPasswordRequired
	}

	user := &User{
		ID:        uuid.New(),
		Email:     email,
		Name:      name,
		Password:  password, // Should be hashed before setting
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	return user, nil
}

// NewUserAggregate creates a new user aggregate
func NewUserAggregate(user *User) *UserAggregate {
	return &UserAggregate{
		User:         user,
		domainEvents: make([]interface{}, 0),
	}
}

// GetID returns the user ID
func (u *User) GetID() uuid.UUID {
	return u.ID
}

// GetEmail returns the user email
func (u *User) GetEmail() string {
	return u.Email
}

// GetName returns the user name
func (u *User) GetName() string {
	return u.Name
}

// GetPassword returns the hashed password
func (u *User) GetPassword() string {
	return u.Password
}

// UpdatePassword updates the user password
func (u *User) UpdatePassword(newPassword string) {
	u.Password = newPassword
	u.UpdatedAt = time.Now()
}

// UpdateProfile updates the user profile
func (u *User) UpdateProfile(name string) {
	if name != "" {
		u.Name = name
		u.UpdatedAt = time.Now()
	}
}

// Domain Events methods for aggregate
func (ua *UserAggregate) AddDomainEvent(event interface{}) {
	ua.domainEvents = append(ua.domainEvents, event)
}

func (ua *UserAggregate) GetDomainEvents() []interface{} {
	return ua.domainEvents
}

func (ua *UserAggregate) ClearDomainEvents() {
	ua.domainEvents = make([]interface{}, 0)
}