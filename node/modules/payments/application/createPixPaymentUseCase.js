import { PixPayment } from "../domain/pixPayment.js";

export class CreatePixPaymentUseCase {
  constructor(repository, gateway) {
    this.repository = repository;
    this.gateway = gateway;
  }

  async execute(amount) {
    const payment = new PixPayment({ amount });
    const saved = await this.repository.save(payment);
    this.gateway.notifyCreation(saved);
    return saved;
  }
}
