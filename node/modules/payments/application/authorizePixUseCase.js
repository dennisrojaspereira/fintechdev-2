export class AuthorizePixUseCase {
  constructor(repository, gateway) {
    this.repository = repository;
    this.gateway = gateway;
  }

  async execute(id) {
    const payment = await this.repository.findById(id);
    if (!payment) throw new Error("payment not found");
    payment.authorize();
    const saved = await this.repository.save(payment);
    this.gateway.notifyAuthorization(saved);
    return saved;
  }
}
