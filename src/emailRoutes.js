import express from "express";
import { sendEmail } from "./emailService.js";

const router = express.Router();

router.post("/send", async (req, res, next) => {
  try {
    const { to, subject, text, html } = req.body;
    if (!to || !subject || (!text && !html)) {
      return res.status(400).json({ error: "to, subject, and text or html are required" });
    }

    const info = await sendEmail({ to, subject, text, html });
    res.status(202).json({ message: "Email queued", messageId: info.messageId });
  } catch (error) {
    next(error);
  }
});

export default router;
