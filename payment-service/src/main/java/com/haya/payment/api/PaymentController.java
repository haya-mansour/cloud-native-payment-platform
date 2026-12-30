package com.haya.payment.api;

import com.haya.payment.domain.Payment;
import com.haya.payment.service.PaymentService;
import jakarta.validation.Valid;
import org.springframework.http.HttpStatus;
import org.springframework.web.bind.annotation.*;
import org.springframework.web.server.ResponseStatusException;

import java.util.UUID;

@RestController
@RequestMapping("/api/payments")
public class PaymentController {

    private final PaymentService service;

    public PaymentController(PaymentService service) {
        this.service = service;
    }

    @PostMapping
    @ResponseStatus(HttpStatus.CREATED)
    public Payment create(
        @Valid @RequestBody CreatePaymentRequest request
    ) {
        return service.create(request);
    }

    @GetMapping("/{id}")
    public Payment findById(@PathVariable UUID id) {
        return service.findById(id)
            .orElseThrow(() ->
                new ResponseStatusException(HttpStatus.NOT_FOUND));
    }
}
