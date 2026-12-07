package transport_user

import (
	"time"
	"url_shorter/internal/domain"
)

type UserDTOResponse struct {
	ID        int       `json:"id" example:"1"`
	Username  string    `json:"username" example:"alice"`
	CreatedAt time.Time `json:"created_at" example:"2026-02-26T10:30:00Z"`
}

type CreateUserDTORequest struct {
	Username string `json:"username" example:"alice"`
}

type UpdateUserDTORequest struct {
	Username string `json:"username" example:"alice"`
}

func userDTOFromDomain(user domain.User) UserDTOResponse {
	return UserDTOResponse{
		ID:        user.ID,
		Username:  user.Username,
		CreatedAt: user.CreatedAt,
	}
}

func userDTOFromDomains(users []domain.User) []UserDTOResponse {
	dtos := make([]UserDTOResponse, len(users))

	for i, user := range users {
		dtos[i] = userDTOFromDomain(user)
	}

	return dtos
}

func (r CreateUserDTORequest) toDomain() domain.User {
	return domain.User{
		Username: r.Username,
	}
}

func (r UpdateUserDTORequest) toDomain() domain.User {
	return domain.User{
		Username: r.Username,
	}
}
