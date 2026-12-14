package service

import (
	"context"
	"errors"
	"strings"
	"time"
)

// HasActiveRefreshFamily 确认来源登录会话仍有有效的刷新令牌，避免已退出的 access token 换取画布会话。
func (s *AuthService) HasActiveRefreshFamily(ctx context.Context, userID int64, familyID string) (bool, error) {
	if s.refreshTokenCache == nil || familyID == "" {
		return false, nil
	}
	hashes, err := s.refreshTokenCache.GetFamilyTokenHashes(ctx, familyID)
	if err != nil {
		return false, ErrServiceUnavailable
	}
	for _, hash := range hashes {
		data, err := s.refreshTokenCache.GetRefreshToken(ctx, hash)
		if errors.Is(err, ErrRefreshTokenNotFound) {
			continue
		}
		if err != nil {
			return false, ErrServiceUnavailable
		}
		if data.UserID == userID && time.Now().Before(data.ExpiresAt) {
			return true, nil
		}
	}
	return false, nil
}

// RevokeSessionByRefreshToken 将中转站当前登录会话及其画布会话一并撤销。
func (s *AuthService) RevokeSessionByRefreshToken(ctx context.Context, token string) error {
	if s.refreshTokenCache == nil || len(token) > maxTokenLength || !strings.HasPrefix(token, refreshTokenPrefix) {
		return ErrRefreshTokenInvalid
	}
	data, err := s.refreshTokenCache.GetRefreshToken(ctx, hashToken(token))
	if err != nil {
		return err
	}
	return s.refreshTokenCache.DeleteTokenFamily(ctx, data.FamilyID)
}
