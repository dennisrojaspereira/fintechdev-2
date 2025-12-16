package application

import "fintech-go/domains/payments"

type CreatePixPaymentUseCase struct {
	repo    payments.PixPaymentRepository
	gateway payments.PixGateway
}

func NewCreatePixPaymentUseCase(repo payments.PixPaymentRepository, gateway payments.PixGateway) *CreatePixPaymentUseCase {
	return &CreatePixPaymentUseCase{repo: repo, gateway: gateway}
}

func (uc *CreatePixPaymentUseCase) Execute(amount float64) (*payments.PixPayment, error) {
	payment, err := payments.NewPixPayment(amount)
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
