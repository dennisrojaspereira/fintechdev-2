package com.acme.fintech.domains.payments;

import java.util.Optional;

public interface PixPaymentRepository {
  PixPayment save(PixPayment payment);
  Optional<PixPayment> findById(Long id);
}
