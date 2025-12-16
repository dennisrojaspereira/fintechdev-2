package application

import "fintech-go/modules/payments/domain"

type CreatePixPaymentUseCase struct {
	repo    domain.PixPaymentRepository
	gateway domain.PixGateway
}

func NewCreatePixPaymentUseCase(repo domain.PixPaymentRepository, gateway domain.PixGateway) *CreatePixPaymentUseCase {
	return &CreatePixPaymentUseCase{repo: repo, gateway: gateway}
}

func (uc *CreatePixPaymentUseCase) Execute(amount float64) (*domain.PixPayment, error) {
	payment, err := domain.NewPixPayment(amount)
	if err != nil {
		return nil, err
	}
	saved, err := uc.repo.Save(payment)
	if err != nil {
		return nil, err
	}
	uc.gateway.NotifyCreation(saved)
	return saved, nil
}
