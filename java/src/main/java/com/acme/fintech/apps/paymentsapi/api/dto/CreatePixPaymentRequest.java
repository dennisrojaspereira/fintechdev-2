package com.acme.fintech.apps.paymentsapi.api.dto;

import java.math.BigDecimal;

public record CreatePixPaymentRequest(BigDecimal amount) {}
