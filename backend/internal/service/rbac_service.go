package service

import (
	"context"

	"github.com/authora/backend/internal/domain"
)

type RBACRepository interface {
	HasPermission(ctx context.Context, userID, appCode, resourceCode, actionCode string) (bool, error)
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
