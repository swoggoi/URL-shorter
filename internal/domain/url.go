package domain

import (
	"net/url"
	"strings"
	"time"
	core_errors "url_shorter/internal/errors"
)

type Url struct {
	ID           int
	Url          string
	CreatedAt    time.Time
	ExpiredAt    *time.Time
	AuthorUserID *int
}

func NewUrl(
	id int,
	url string,
	createdAt time.Time,
	expiredAt *time.Time,
	authorUserID *int,
) (Url, error) {
	u := Url{
		ID:           id,
		Url:          url,
		CreatedAt:    createdAt,
		ExpiredAt:    expiredAt,
		AuthorUserID: authorUserID,
	}

	err := u.Validate()
	if err != nil {
		return Url{}, err
	}
	return u, nil
}

func (u *Url) Validate() error {
	if strings.TrimSpace(u.Url) == "" {
		return core_errors.ErrEmptyURL
	}
	parsedUrl, err := url.ParseRequestURI(u.Url)
	if err != nil {
		return core_errors.ErrInvalidURL
	}
	if parsedUrl.Scheme != "http" && parsedUrl.Scheme != "https" {
		return core_errors.ErrInvalidScheme
	}
	if u.CreatedAt.IsZero() {
		return core_errors.ErrEmptyCreatedAt
	}

	if u.ExpiredAt != nil && !u.ExpiredAt.After(u.CreatedAt) {
		return core_errors.ErrInvalidExpire
	}

	return nil
}
