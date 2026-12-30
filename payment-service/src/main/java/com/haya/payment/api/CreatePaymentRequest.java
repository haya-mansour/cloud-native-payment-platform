package com.haya.payment.api;

import java.math.BigDecimal;
import jakarta.validation.constraints.*;

public record CreatePaymentRequest(
    @NotBlank String accountId,
    @NotNull @DecimalMin("0.01")
    @Digits(integer = 12, fraction = 2)
    BigDecimal amount,
    @NotBlank @Pattern(regexp = "[A-Z]{3}") String currency
) {}
