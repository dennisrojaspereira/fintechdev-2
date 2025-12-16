package com.acme.fintech.modules.payments.domain;

import java.util.Optional;

public interface PixPaymentRepository {
  PixPayment save(PixPayment payment);
  Optional<PixPayment> findById(Long id);
}
