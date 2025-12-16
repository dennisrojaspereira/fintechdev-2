package com.acme.fintech.domains.payments;

public interface PixGateway {
  void notifyCreation(PixPayment payment);
  void notifyAuthorization(PixPayment payment);
  void notifySettlement(PixPayment payment);
}
