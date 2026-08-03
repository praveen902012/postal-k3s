import request from "supertest";
import express from "express";
import { describe, it, expect } from "vitest";
import emailRouter from "../src/emailRoutes.js";

const app = express();
app.use(express.json());
app.use("/email", emailRouter);

describe("POST /email/send", () => {
  it("returns 400 when required fields are missing", async () => {
    const response = await request(app).post("/email/send").send({});
    expect(response.status).toBe(400);
    expect(response.body.error).toMatch(/to, subject/);
  });
});
