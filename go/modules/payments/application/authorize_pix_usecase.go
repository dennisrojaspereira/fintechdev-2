package application

import (
	"errors"
	"fintech-go/modules/payments/domain"
)

type AuthorizePixUseCase struct {
	repo    domain.PixPaymentRepository
	gateway domain.PixGateway
}

func NewAuthorizePixUseCase(repo domain.PixPaymentRepository, gateway domain.PixGateway) *AuthorizePixUseCase {
	return &AuthorizePixUseCase{repo: repo, gateway: gateway}
}

func (uc *AuthorizePixUseCase) Execute(id int64) (*domain.PixPayment, error) {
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
