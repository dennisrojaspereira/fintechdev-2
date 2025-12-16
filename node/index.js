import express from "express";
import pg from "pg";
import { buildPaymentsRouter } from "./modules/payments/api/paymentsFacade.js";
import { CreatePixPaymentUseCase } from "./modules/payments/application/createPixPaymentUseCase.js";
import { AuthorizePixUseCase } from "./modules/payments/application/authorizePixUseCase.js";
import { SettlePixUseCase } from "./modules/payments/application/settlePixUseCase.js";
import { BacenPixGateway } from "./modules/payments/infra/pix/bacenPixGateway.js";
import { PgPixPaymentRepository } from "./modules/payments/infra/persistence/pgPixPaymentRepository.js";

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

app.listen(port, "0.0.0.0", () => {
  console.log(`node-service listening on :${port}`);
});
