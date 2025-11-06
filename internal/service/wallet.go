package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/AsryanAA/wallet_service/internal/models"
	"github.com/AsryanAA/wallet_service/internal/repository"
)

type WalletService struct {
	repo *repository.Repo
}

func NewWalletService(r *repository.Repo) *WalletService {
	return &WalletService{repo: r}
}

func (s *WalletService) Get(ctx context.Context, id uuid.UUID) (int64, error) {
	return s.repo.GetBalance(ctx, id)
}

func (s *WalletService) Apply(ctx context.Context, req models.OperationRequest) (int64, error) {
	if req.Amount <= 0 {
		return 0, errors.New("amount must be > 0")
	}

	return s.repo.ApplyOperation(ctx, req.WalletID, string(req.OperationType), req.Amount)
}
