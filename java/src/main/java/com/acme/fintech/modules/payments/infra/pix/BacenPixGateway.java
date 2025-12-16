package com.acme.fintech.modules.payments.infra.pix;

import com.acme.fintech.modules.payments.domain.PixGateway;
import com.acme.fintech.modules.payments.domain.PixPayment;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Component;

@Component
public class BacenPixGateway implements PixGateway {
  private static final Logger log = LoggerFactory.getLogger(BacenPixGateway.class);

  @Override
  public void notifyCreation(PixPayment payment) {
    log.info("[bacen] created pix payment id={} amount={}", payment.getId(), payment.getAmount());
  }

  @Override
  public void notifyAuthorization(PixPayment payment) {
    log.info("[bacen] authorized pix payment id={}", payment.getId());
  }

  @Override
  public void notifySettlement(PixPayment payment) {
    log.info("[bacen] settled pix payment id={}", payment.getId());
  }
}
