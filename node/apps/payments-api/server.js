import express from "express";
import pg from "pg";
import { buildPaymentsRouter } from "./api/paymentsRouter.js";
import { CreatePixPaymentUseCase } from "../../domains/payments/application/createPixPaymentUseCase.js";
import { AuthorizePixUseCase } from "../../domains/payments/application/authorizePixUseCase.js";
import { SettlePixUseCase } from "../../domains/payments/application/settlePixUseCase.js";
import { BacenPixGateway } from "../../infra/messaging/pix/bacenPixGateway.js";
import { PgPixPaymentRepository } from "../../infra/database/payments/pgPixPaymentRepository.js";

const { Pool } = pg;

const port = process.env.PORT || 8080;
const dsn = process.env.DATABASE_URL;
if (!dsn) {
  console.error("DATABASE_URL is required");
  process.exit(1);
}

const pool = new Pool({ connectionString: dsn });
const repository = new PgPixPaymentRepository(pool);
const gateway = new BacenPixGateway();

const paymentsRouter = buildPaymentsRouter({
  createPixPaymentUseCase: new CreatePixPaymentUseCase(repository, gateway),
  authorizePixUseCase: new AuthorizePixUseCase(repository, gateway),
  settlePixUseCase: new SettlePixUseCase(repository, gateway),
  repository,
});

const app = express();
app.use(express.json());
app.use("/payments", paymentsRouter);
app.get("/health", (_req, res) => res.json({ status: "ok" }));

app.listen(port, "0.0.0.0", () => {
  console.log(`payments-api listening on :${port}`);
});
