import { PixPayment } from "../../domains/payments/pixPayment.js";
import { PaymentStatus } from "../../domains/payments/paymentStatus.js";

export class PgPixPaymentRepository {
  constructor(pool) {
    this.pool = pool;
  }

  async save(payment) {
    if (!payment.id) {
      const result = await this.pool.query(
        "INSERT INTO pix_payments(amount, status) VALUES ($1, $2) RETURNING id, created_at",
        [payment.amount, payment.status]
      );
      const row = result.rows[0];
      return new PixPayment({
        id: Number(row.id),
        amount: payment.amount,
        status: payment.status,
        createdAt: row.created_at ? new Date(row.created_at) : null,
      });
    }

    await this.pool.query("UPDATE pix_payments SET status = $1 WHERE id = $2", [payment.status, payment.id]);
    const read = await this.findById(payment.id);
    if (!read) {
      throw new Error("payment not found after update");
    }
    return read;
  }

  async findById(id) {
    const result = await this.pool.query(
      "SELECT id, amount, status, created_at FROM pix_payments WHERE id = $1",
      [id]
    );
    const row = result.rows[0];
    if (!row) return null;
    const status = Object.values(PaymentStatus).includes(row.status)
      ? row.status
      : PaymentStatus.CREATED;
    return new PixPayment({
      id: Number(row.id),
      amount: Number(row.amount),
      status,
      createdAt: row.created_at ? new Date(row.created_at) : null,
    });
  }
}
