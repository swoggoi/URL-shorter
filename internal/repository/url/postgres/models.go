package repository_url

import (
	"time"

	"url_shorter/internal/domain"
)

type UrlModel struct {
	ID           int
	Url          string
	CreatedAt    time.Time
	ExpiredAt    *time.Time
	AuthorUserID *int
}

func urlDomainFromModel(url UrlModel) domain.Url {
	return domain.Url{
		ID:           url.ID,
		Url:          url.Url,
		CreatedAt:    url.CreatedAt,
		ExpiredAt:    url.ExpiredAt,
		AuthorUserID: url.AuthorUserID,
	}
}

func urlDomainsFromModel(urls []UrlModel) []domain.Url {
	urlDomains := make([]domain.Url, len(urls))

	for i, url := range urls {
		urlDomains[i] = urlDomainFromModel(url)
	}

	return urlDomains
}
