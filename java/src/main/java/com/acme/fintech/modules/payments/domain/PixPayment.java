package com.acme.fintech.modules.payments.domain;

import java.math.BigDecimal;
import java.time.OffsetDateTime;
import java.util.Objects;

public class PixPayment {
  private Long id;
  private BigDecimal amount;
  private PaymentStatus status;
  private OffsetDateTime createdAt;

  private PixPayment(Long id, BigDecimal amount, PaymentStatus status, OffsetDateTime createdAt) {
    this.id = id;
    this.amount = amount;
    this.status = status;
    this.createdAt = createdAt;
  }

  public static PixPayment create(BigDecimal amount) {
    validateAmount(amount);
    return new PixPayment(null, amount, PaymentStatus.CREATED, null);
  }

  public static PixPayment withExisting(Long id, BigDecimal amount, PaymentStatus status, OffsetDateTime createdAt) {
    Objects.requireNonNull(id, "id is required");
    validateAmount(amount);
    Objects.requireNonNull(status, "status is required");
    return new PixPayment(id, amount, status, createdAt);
  }

  public void authorize() {
    if (status != PaymentStatus.CREATED) {
      throw new IllegalStateException("Only CREATED payments can be authorized");
    }
    status = PaymentStatus.AUTHORIZED;
  }

  public void settle() {
    if (status != PaymentStatus.AUTHORIZED) {
      throw new IllegalStateException("Only AUTHORIZED payments can be settled");
    }
    status = PaymentStatus.SETTLED;
  }

  private static void validateAmount(BigDecimal amount) {
    if (amount == null || amount.compareTo(BigDecimal.ZERO) <= 0) {
      throw new IllegalArgumentException("amount must be > 0");
    }
  }

  public Long getId() {
    return id;
  }

  public BigDecimal getAmount() {
    return amount;
  }

  public PaymentStatus getStatus() {
    return status;
  }

  public OffsetDateTime getCreatedAt() {
    return createdAt;
  }
}
