package application

import (
	"errors"
	"fintech-go/modules/payments/domain"
)

type SettlePixUseCase struct {
	repo    domain.PixPaymentRepository
	gateway domain.PixGateway
}

func NewSettlePixUseCase(repo domain.PixPaymentRepository, gateway domain.PixGateway) *SettlePixUseCase {
	return &SettlePixUseCase{repo: repo, gateway: gateway}
}

func (uc *SettlePixUseCase) Execute(id int64) (*domain.PixPayment, error) {
	payment, err := uc.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if payment == nil {
		return nil, errors.New("payment not found")
	}
	if err := payment.Settle(); err != nil {
		return nil, err
	}
	saved, err := uc.repo.Save(payment)
	if err != nil {
		return nil, err
	}
	uc.gateway.NotifySettlement(saved)
	return saved, nil
}
