package application

import (
	"errors"
	"fintech-go/domains/payments"
)

type AuthorizePixUseCase struct {
	repo    payments.PixPaymentRepository
	gateway payments.PixGateway
}

func NewAuthorizePixUseCase(repo payments.PixPaymentRepository, gateway payments.PixGateway) *AuthorizePixUseCase {
	return &AuthorizePixUseCase{repo: repo, gateway: gateway}
}

func (uc *AuthorizePixUseCase) Execute(id int64) (*payments.PixPayment, error) {
	payment, err := uc.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if payment == nil {
		return nil, errors.New("payment not found")
	}
	if err := payment.Authorize(); err != nil {
		return nil, err
	}
	saved, err := uc.repo.Save(payment)
	if err != nil {
		return nil, err
	}
	uc.gateway.NotifyAuthorization(saved)
	return saved, nil
}
