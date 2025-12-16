import express from "express";

export function buildPaymentsRouter({
  createPixPaymentUseCase,
  authorizePixUseCase,
  settlePixUseCase,
  repository,
}) {
  const router = express.Router();

  router.get("/health", (_req, res) => res.json({ status: "ok" }));

  router.post("/pix", async (req, res) => {
    const amount = Number(req.body?.amount);
    if (!Number.isFinite(amount) || amount <= 0) {
      return res.status(400).send("amount must be > 0");
    }
    try {
      const payment = await createPixPaymentUseCase.execute(amount);
      res.json(payment);
    } catch (err) {
      res.status(500).send(err.message);
    }
  });

  router.post("/pix/:id/authorize", async (req, res) => {
    try {
      const payment = await authorizePixUseCase.execute(Number(req.params.id));
      res.json(payment);
    } catch (err) {
      const status = err.message === "payment not found" ? 404 : 400;
      res.status(status).send(err.message);
    }
  });

  router.post("/pix/:id/settle", async (req, res) => {
    try {
      const payment = await settlePixUseCase.execute(Number(req.params.id));
      res.json(payment);
    } catch (err) {
      const status = err.message === "payment not found" ? 404 : 400;
      res.status(status).send(err.message);
    }
  });

  router.get("/pix/:id", async (req, res) => {
    const payment = await repository.findById(Number(req.params.id));
    if (!payment) return res.status(404).send("payment not found");
    res.json(payment);
  });

  return router;
}
