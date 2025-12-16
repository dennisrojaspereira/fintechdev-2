package pix

import (
	"fintech-go/modules/payments/domain"
	"log"
)

type BacenPixGateway struct{}

func NewBacenPixGateway() *BacenPixGateway { return &BacenPixGateway{} }

func (g *BacenPixGateway) NotifyCreation(payment *domain.PixPayment) {
	log.Printf("[bacen] created pix payment id=%d amount=%.2f", payment.ID, payment.Amount)
}

func (g *BacenPixGateway) NotifyAuthorization(payment *domain.PixPayment) {
	log.Printf("[bacen] authorized pix payment id=%d", payment.ID)
}

func (g *BacenPixGateway) NotifySettlement(payment *domain.PixPayment) {
	log.Printf("[bacen] settled pix payment id=%d", payment.ID)
}
