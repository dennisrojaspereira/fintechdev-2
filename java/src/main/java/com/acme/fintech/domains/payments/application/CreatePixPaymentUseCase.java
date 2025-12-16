package com.acme.fintech.domains.payments.application;

import com.acme.fintech.domains.payments.PixGateway;
import com.acme.fintech.domains.payments.PixPayment;
import com.acme.fintech.domains.payments.PixPaymentRepository;
import org.springframework.stereotype.Service;

import java.math.BigDecimal;

@Service
public class CreatePixPaymentUseCase {
  private final PixPaymentRepository repository;
  private final PixGateway pixGateway;

  public CreatePixPaymentUseCase(PixPaymentRepository repository, PixGateway pixGateway) {
    this.repository = repository;
    this.pixGateway = pixGateway;
  }

  public PixPayment execute(BigDecimal amount) {
    PixPayment payment = PixPayment.create(amount);
    PixPayment saved = repository.save(payment);
    pixGateway.notifyCreation(saved);
    return saved;
  }
}
