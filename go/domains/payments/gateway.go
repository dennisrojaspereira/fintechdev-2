package payments

type PixGateway interface {
	NotifyCreation(payment *PixPayment)
	NotifyAuthorization(payment *PixPayment)
	NotifySettlement(payment *PixPayment)
}
