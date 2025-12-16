package com.acme.fintech.apps.paymentsapi;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;

@SpringBootApplication(scanBasePackages = "com.acme.fintech")
public class PaymentsApiApplication {
  public static void main(String[] args) {
    SpringApplication.run(PaymentsApiApplication.class, args);
  }
}
