const express = require('express');
const router = express.Router();
const receiptController = require('../controllers/receiptController');

// POST /api/receipts/verify - Verify a receipt
router.post('/verify', (req, res) => receiptController.verifyReceipt(req, res));

// GET /api/receipts - Get all receipts with pagination
router.get('/', (req, res) => receiptController.getAllReceipts(req, res));

// GET /api/receipts/user/:userId - Get receipts by user ID
router.get('/user/:userId', (req, res) => receiptController.getReceiptsByUserId(req, res));

// GET /api/receipts/platform/:platform - Get receipts by platform
router.get('/platform/:platform', (req, res) => receiptController.getReceiptsByPlatform(req, res));

module.exports = router;
