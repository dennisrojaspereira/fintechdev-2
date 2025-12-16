package com.acme.fintech.domains.payments.application;

import com.acme.fintech.domains.payments.PixGateway;
import com.acme.fintech.domains.payments.PixPayment;
import com.acme.fintech.domains.payments.PixPaymentRepository;
import org.springframework.stereotype.Service;

@Service
public class AuthorizePixUseCase {
  private final PixPaymentRepository repository;
  private final PixGateway pixGateway;

  public AuthorizePixUseCase(PixPaymentRepository repository, PixGateway pixGateway) {
    this.repository = repository;
    this.pixGateway = pixGateway;
  }

  public PixPayment execute(Long paymentId) {
    PixPayment payment = repository.findById(paymentId)
        .orElseThrow(() -> new IllegalArgumentException("payment not found"));
    payment.authorize();
    PixPayment saved = repository.save(payment);
    pixGateway.notifyAuthorization(saved);
    return saved;
  }
}
