export class SettlePixUseCase {
  constructor(repository, gateway) {
    this.repository = repository;
    this.gateway = gateway;
  }

  async execute(id) {
    const payment = await this.repository.findById(id);
    if (!payment) throw new Error("payment not found");
    payment.settle();
    const saved = await this.repository.save(payment);
    this.gateway.notifySettlement(saved);
    return saved;
  }
}
