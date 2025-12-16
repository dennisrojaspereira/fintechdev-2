package pixmsg

import (
	"fintech-go/domains/payments"
	"log"
)

type BacenPixGateway struct{}

func NewBacenPixGateway() *BacenPixGateway { return &BacenPixGateway{} }

func (g *BacenPixGateway) NotifyCreation(payment *payments.PixPayment) {
	log.Printf("[bacen] created pix payment id=%d amount=%.2f", payment.ID, payment.Amount)
}

func (g *BacenPixGateway) NotifyAuthorization(payment *payments.PixPayment) {
	log.Printf("[bacen] authorized pix payment id=%d", payment.ID)
}

func (g *BacenPixGateway) NotifySettlement(payment *payments.PixPayment) {
	log.Printf("[bacen] settled pix payment id=%d", payment.ID)
}
