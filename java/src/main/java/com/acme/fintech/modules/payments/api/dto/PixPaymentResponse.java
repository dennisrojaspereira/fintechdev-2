package com.acme.fintech.modules.payments.api.dto;

import com.acme.fintech.modules.payments.domain.PixPayment;
import com.acme.fintech.modules.payments.domain.PaymentStatus;

import java.math.BigDecimal;
import java.time.OffsetDateTime;

public record PixPaymentResponse(Long id, BigDecimal amount, PaymentStatus status, OffsetDateTime createdAt) {
  public static PixPaymentResponse from(PixPayment payment) {
    return new PixPaymentResponse(payment.getId(), payment.getAmount(), payment.getStatus(), payment.getCreatedAt());
  }
}
