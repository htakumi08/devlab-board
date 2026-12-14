package models

import (
	"strconv"
	"time"
)

// User maps the existing users table. Its public JSON ID is the stable UUID;
// the database key and password hash are kept private.
type User struct {
	ID           int64     `json:"-"`
	PublicID     string    `json:"id"`
	Name         string    `json:"name"`
	Role         string    `json:"role"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	CreatedAt    time.Time `json:"-"`
	UpdatedAt    time.Time `json:"-"`
}

func (User) TableName() string { return "users" }

// AuthIdentifier returns the internal database key used in session data.
func (u User) AuthIdentifier() string { return strconv.FormatInt(u.ID, 10) }

// AuthPassword returns the stored password hash.
func (u User) AuthPassword() string { return u.PasswordHash }

// AuthRememberToken is empty because the existing schema has no remember token.
func (User) AuthRememberToken() string { return "" }
