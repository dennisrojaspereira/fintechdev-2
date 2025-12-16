package com.acme.fintech.modules.payments.domain;

public interface PixGateway {
  void notifyCreation(PixPayment payment);
  void notifyAuthorization(PixPayment payment);
  void notifySettlement(PixPayment payment);
}
