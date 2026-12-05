package repository_user

import (
	"time"
	"url_shorter/internal/domain"
)

type UserModel struct {
	ID        int
	Username  string
	CreatedAt time.Time
}

func userDomainsFromModels(users []UserModel) []domain.User {
	userDomains := make([]domain.User, len(users))

	for i, user := range users {
		userDomains[i], _ = domain.NewUser(
			user.ID,
			user.Username,
			user.CreatedAt,
		)
	}
	return userDomains
}
