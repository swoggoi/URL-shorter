package domain

import (
	"strings"
	"time"
	core_errors "url_shorter/internal/errors"
)

type User struct {
	ID        int
	Username  string
	CreatedAt time.Time
}

func NewUser(
	id int,
	username string,
	createdAt time.Time,
) (User, error) {
	u := User{
		ID:        id,
		Username:  strings.TrimSpace(username),
		CreatedAt: createdAt,
	}

	if err := u.Validate(); err != nil {
		return User{}, err
	}

	return u, nil
}
func (u *User) Validate() error {
	if strings.TrimSpace(u.Username) == "" {
		return core_errors.ErrEmptyUsername
	}
	if u.CreatedAt.IsZero() {
		return core_errors.ErrEmptyCreatedAt
	}

	return nil
}
