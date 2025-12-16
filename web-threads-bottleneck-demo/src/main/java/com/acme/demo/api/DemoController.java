package com.acme.demo.api;

import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class DemoController {

  @GetMapping("/blocking")
  public Result blocking(@RequestParam(defaultValue = "200") long sleepMs) throws InterruptedException {
    long start = System.nanoTime();
    Thread.sleep(sleepMs); // simula I/O bloqueante (segura a thread do servidor)
    long elapsedMs = (System.nanoTime() - start) / 1_000_000;
    return new Result("ok", "blocking", elapsedMs, Thread.currentThread().getName());
  }

  @GetMapping("/cpu")
  public Result cpu(@RequestParam(defaultValue = "1500000") int work) {
    long start = System.nanoTime();
    // simula CPU-bound segurando a thread. work controla o custo.
    double x = 0;
    for (int i = 1; i <= work; i++) {
      x += Math.sqrt(i) * Math.sin(i);
    }
    long elapsedMs = (System.nanoTime() - start) / 1_000_000;
    return new Result("ok", "cpu", elapsedMs, Thread.currentThread().getName());
  }

  public record Result(String status, String mode, long elapsedMs, String thread) {}
}
