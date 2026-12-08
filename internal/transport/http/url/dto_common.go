package transport_url

import (
	"strings"
	"time"

	"url_shorter/internal/domain"
)

type UrlDTOResponse struct {
	ID        int        `json:"id" example:"10"`
	Url       string     `json:"url" example:"https://www.google.com"`
	CreatedAt time.Time  `json:"created_at" example:"2026-02-26T10:30:00Z"`
	ExpiredAt *time.Time `json:"expired_at" example:"null"`
}

type CreateUrlDTORequest struct {
	Url       string     `json:"url" example:"https://www.google.com"`
	ExpiredAt *time.Time `json:"expired_at" example:"2026-03-26T10:30:00Z"`
}

func urlDTOFromDomain(url domain.Url) UrlDTOResponse {
	return UrlDTOResponse{
		ID:        url.ID,
		Url:       url.Url,
		CreatedAt: url.CreatedAt,
		ExpiredAt: url.ExpiredAt,
	}
}

func urlDTOFromDomains(urls []domain.Url) []UrlDTOResponse {
	dtos := make([]UrlDTOResponse, len(urls))

	for i, url := range urls {
		dtos[i] = urlDTOFromDomain(url)
	}

	return dtos
}

func (r CreateUrlDTORequest) toDomain() domain.Url {
	return domain.Url{
		Url:       strings.TrimSpace(r.Url),
		ExpiredAt: r.ExpiredAt,
	}
}
