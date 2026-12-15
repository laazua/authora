package service

import (
	"context"

	"github.com/authora/backend/internal/domain"
)

type RBACRepository interface {
	HasPermission(ctx context.Context, userID, appCode, resourceCode, actionCode string) (bool, error)
	ListEffectivePermissions(ctx context.Context, userID, appCode string) ([]domain.PermissionCode, error)
}

type RBACService struct {
	repo RBACRepository
}

func NewRBACService(repo RBACRepository) *RBACService { return &RBACService{repo: repo} }

func (s *RBACService) Authorize(ctx context.Context, subject domain.Subject, appCode, resourceCode, actionCode string) (bool, error) {
	if subject.UserID == "" || appCode == "" || resourceCode == "" || actionCode == "" {
		return false, nil
	}
	return s.repo.HasPermission(ctx, subject.UserID, appCode, resourceCode, actionCode)
}

func (s *RBACService) ListMyPermissions(ctx context.Context, subject domain.Subject, appCode string) ([]domain.PermissionCode, error) {
	if subject.UserID == "" || appCode == "" {
		return nil, domain.ErrInvalidArgument
	}
	return s.repo.ListEffectivePermissions(ctx, subject.UserID, appCode)
}
