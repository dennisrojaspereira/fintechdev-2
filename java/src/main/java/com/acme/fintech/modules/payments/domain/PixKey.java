package com.acme.fintech.modules.payments.domain;

import java.util.Objects;

public final class PixKey {
  private final String value;

  public PixKey(String value) {
    if (value == null || value.isBlank()) {
      throw new IllegalArgumentException("pix key is required");
    }
    this.value = value;
  }

  public String value() {
    return value;
  }

  @Override
  public boolean equals(Object o) {
    if (this == o) return true;
    if (o == null || getClass() != o.getClass()) return false;
    PixKey pixKey = (PixKey) o;
    return value.equals(pixKey.value);
  }

  @Override
  public int hashCode() {
    return Objects.hash(value);
  }

  @Override
  public String toString() {
    return value;
  }
}
