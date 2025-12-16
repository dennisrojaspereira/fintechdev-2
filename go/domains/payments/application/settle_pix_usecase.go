package application

import (
	"errors"
	"fintech-go/domains/payments"
)

type SettlePixUseCase struct {
	repo    payments.PixPaymentRepository
	gateway payments.PixGateway
}

func NewSettlePixUseCase(repo payments.PixPaymentRepository, gateway payments.PixGateway) *SettlePixUseCase {
	return &SettlePixUseCase{repo: repo, gateway: gateway}
}

func (uc *SettlePixUseCase) Execute(id int64) (*payments.PixPayment, error) {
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
