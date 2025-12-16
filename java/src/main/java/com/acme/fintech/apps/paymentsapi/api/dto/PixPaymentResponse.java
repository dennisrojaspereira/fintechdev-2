package com.acme.fintech.apps.paymentsapi.api.dto;

import com.acme.fintech.domains.payments.PixPayment;
import com.acme.fintech.domains.payments.PaymentStatus;

import java.math.BigDecimal;
import java.time.OffsetDateTime;

public record PixPaymentResponse(Long id, BigDecimal amount, PaymentStatus status, OffsetDateTime createdAt) {
  public static PixPaymentResponse from(PixPayment payment) {
    return new PixPaymentResponse(payment.getId(), payment.getAmount(), payment.getStatus(), payment.getCreatedAt());
  }
}
