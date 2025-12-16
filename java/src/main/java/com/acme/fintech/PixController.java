package com.acme.fintech;

import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.web.bind.annotation.*;

import java.math.BigDecimal;
import java.util.Map;

@RestController
public class PixController {

  private final JdbcTemplate jdbc;

  public PixController(JdbcTemplate jdbc) {
    this.jdbc = jdbc;
  }

  @GetMapping("/health")
  public Map<String, String> health() {
    return Map.of("status", "ok");
  }

  record CreatePixRequest(BigDecimal amount) {}

  @PostMapping("/pix")
  public Map<String, Object> create(@RequestBody CreatePixRequest req) {
    if (req == null || req.amount() == null || req.amount().compareTo(BigDecimal.ZERO) <= 0) {
      throw new IllegalArgumentException("amount must be > 0");
    }
    Long id = jdbc.queryForObject(
        "INSERT INTO pix_payments(amount, status) VALUES (?, ?) RETURNING id",
        Long.class,
        req.amount(),
        "CREATED"
    );
    return Map.of("id", id, "amount", req.amount(), "status", "CREATED");
  }
}
