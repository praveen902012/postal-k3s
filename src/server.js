import express from "express";
import dotenv from "dotenv";
import logger from "pino";
import emailRouter from "./emailRoutes.js";

dotenv.config();
const app = express();
const log = logger({ level: process.env.LOG_LEVEL || "info" });

app.use(express.json());
app.use((req, res, next) => {
  log.info({ method: req.method, url: req.url }, "incoming request");
  next();
});

app.use("/email", emailRouter);

app.use((err, req, res, next) => {
  log.error(err, "unhandled error");
  res.status(err.status || 500).json({ error: err.message ?? "Internal Server Error" });
});

const port = process.env.PORT || 3000;
app.listen(port, () => {
  log.info({ port }, "email service started");
});
