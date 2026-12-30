package com.haya.payment.domain;

import java.math.BigDecimal;
import java.time.Instant;
import java.util.UUID;

public record Payment(
    UUID id,
    String accountId,
    BigDecimal amount,
    String currency,
    PaymentStatus status,
    Instant createdAt
) {}
