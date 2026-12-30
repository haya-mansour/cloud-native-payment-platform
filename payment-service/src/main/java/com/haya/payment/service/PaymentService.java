package com.haya.payment.service;

import com.haya.payment.api.CreatePaymentRequest;
import com.haya.payment.domain.*;
import org.springframework.stereotype.Service;

import java.time.Instant;
import java.util.UUID;
import java.util.Map;
import java.util.Optional;
import java.util.concurrent.ConcurrentHashMap;

@Service
public class PaymentService {

    private final Map<UUID, Payment> payments =
        new ConcurrentHashMap<>();

    public Payment create(CreatePaymentRequest request) {

        Payment payment = new Payment(
            UUID.randomUUID(),
            request.accountId(),
            request.amount(),
            request.currency(),
            PaymentStatus.PENDING,
            Instant.now()
        );

        payments.put(payment.id(), payment);
        return payment;
    }

    public Optional<Payment> findById(UUID id) {
        return Optional.ofNullable(payments.get(id));
    }
}
