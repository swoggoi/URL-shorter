package auth_service

import "context"

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	_, jti, err := s.tokens.ParseRefresh(refreshToken)
	if err != nil {
		return err
	}

	return s.refresh.Delete(jti)
}
