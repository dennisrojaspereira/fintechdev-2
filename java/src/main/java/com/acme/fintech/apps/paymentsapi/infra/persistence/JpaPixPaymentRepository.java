package com.acme.fintech.apps.paymentsapi.infra.persistence;

import org.springframework.data.jpa.repository.JpaRepository;

public interface JpaPixPaymentRepository extends JpaRepository<PixPaymentEntity, Long> {
}
