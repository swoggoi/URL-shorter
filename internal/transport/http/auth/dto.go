package transport_auth

import (
	auth_service "url_shorter/internal/service/auth"
)

type LoginDTORequest struct {
	Username string `json:"username" example:"alice"`
}

type RefreshDTORequest struct {
	RefreshToken string `json:"refresh_token"`
}

type TokenDTOResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
}

func tokenDTOFromPair(pair auth_service.TokenPair) TokenDTOResponse {
	return TokenDTOResponse{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    pair.ExpiresIn,
	}
}
