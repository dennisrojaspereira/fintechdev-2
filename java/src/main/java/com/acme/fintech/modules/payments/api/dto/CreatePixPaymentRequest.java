package com.acme.fintech.modules.payments.api.dto;

import java.math.BigDecimal;

public record CreatePixPaymentRequest(BigDecimal amount) {}
