package com.acme.fintech.modules.payments.infra.persistence;

import com.acme.fintech.modules.payments.domain.PixPayment;
import com.acme.fintech.modules.payments.domain.PixPaymentRepository;
import org.springframework.stereotype.Component;

import java.util.Optional;

@Component
public class PixPaymentJpaRepository implements PixPaymentRepository {
  private final JpaPixPaymentRepository jpaRepository;

  public PixPaymentJpaRepository(JpaPixPaymentRepository jpaRepository) {
    this.jpaRepository = jpaRepository;
  }

  @Override
  public PixPayment save(PixPayment payment) {
    PixPaymentEntity entity = toEntity(payment);
    PixPaymentEntity saved = jpaRepository.save(entity);
    return toDomain(saved);
  }

  @Override
  public Optional<PixPayment> findById(Long id) {
    return jpaRepository.findById(id).map(this::toDomain);
  }

  private PixPaymentEntity toEntity(PixPayment payment) {
    PixPaymentEntity entity = new PixPaymentEntity();
    entity.setId(payment.getId());
    entity.setAmount(payment.getAmount());
    entity.setStatus(payment.getStatus());
    entity.setCreatedAt(payment.getCreatedAt());
    return entity;
  }

  private PixPayment toDomain(PixPaymentEntity entity) {
    return PixPayment.withExisting(
        entity.getId(),
        entity.getAmount(),
        entity.getStatus(),
        entity.getCreatedAt()
    );
  }
}
