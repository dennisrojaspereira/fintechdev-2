package com.acme.fintech.apps.paymentsapi.api;

import com.acme.fintech.apps.paymentsapi.api.dto.CreatePixPaymentRequest;
import com.acme.fintech.apps.paymentsapi.api.dto.PixPaymentResponse;
import com.acme.fintech.domains.payments.PixPaymentRepository;
import com.acme.fintech.domains.payments.application.AuthorizePixUseCase;
import com.acme.fintech.domains.payments.application.CreatePixPaymentUseCase;
import com.acme.fintech.domains.payments.application.SettlePixUseCase;
import org.springframework.web.bind.annotation.*;

import java.util.Map;

@RestController
@RequestMapping("/payments/pix")
public class PaymentsController {
  private final CreatePixPaymentUseCase createUseCase;
  private final AuthorizePixUseCase authorizeUseCase;
  private final SettlePixUseCase settleUseCase;
  private final PixPaymentRepository repository;

  public PaymentsController(CreatePixPaymentUseCase createUseCase,
                            AuthorizePixUseCase authorizeUseCase,
                            SettlePixUseCase settleUseCase,
                            PixPaymentRepository repository) {
    this.createUseCase = createUseCase;
    this.authorizeUseCase = authorizeUseCase;
    this.settleUseCase = settleUseCase;
    this.repository = repository;
  }

  @GetMapping("/health")
  public Map<String, String> health() {
    return Map.of("status", "ok");
  }

  @PostMapping
  public PixPaymentResponse create(@RequestBody CreatePixPaymentRequest request) {
    return PixPaymentResponse.from(createUseCase.execute(request.amount()));
  }

  @PostMapping("/{id}/authorize")
  public PixPaymentResponse authorize(@PathVariable("id") Long id) {
    return PixPaymentResponse.from(authorizeUseCase.execute(id));
  }

  @PostMapping("/{id}/settle")
  public PixPaymentResponse settle(@PathVariable("id") Long id) {
    return PixPaymentResponse.from(settleUseCase.execute(id));
  }

  @GetMapping("/{id}")
  public PixPaymentResponse get(@PathVariable("id") Long id) {
    return repository.findById(id)
        .map(PixPaymentResponse::from)
        .orElseThrow(() -> new IllegalArgumentException("payment not found"));
  }
}
