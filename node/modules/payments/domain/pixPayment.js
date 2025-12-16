import { PaymentStatus } from "./paymentStatus.js";

export class PixPayment {
  constructor({ id = null, amount, status = PaymentStatus.CREATED, createdAt = null }) {
    if (!Number.isFinite(amount) || amount <= 0) {
      throw new Error("amount must be > 0");
    }
    if (!Object.values(PaymentStatus).includes(status)) {
      throw new Error("invalid status");
    }
    this.id = id;
    this.amount = amount;
    this.status = status;
    this.createdAt = createdAt;
  }

  authorize() {
    if (this.status !== PaymentStatus.CREATED) {
      throw new Error("Only CREATED payments can be authorized");
    }
    this.status = PaymentStatus.AUTHORIZED;
  }

  settle() {
    if (this.status !== PaymentStatus.AUTHORIZED) {
      throw new Error("Only AUTHORIZED payments can be settled");
    }
    this.status = PaymentStatus.SETTLED;
  }
}
