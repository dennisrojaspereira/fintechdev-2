package com.acme.fintech.modules.payments.infra.persistence;

import org.springframework.data.jpa.repository.JpaRepository;

public interface JpaPixPaymentRepository extends JpaRepository<PixPaymentEntity, Long> {
}
