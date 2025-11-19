const receiptService = require('../services/receiptService');

class ReceiptController {
  async verifyReceipt(req, res) {
    try {
      const result = await receiptService.verifyReceipt(req.body);
      res.json(result);
    } catch (error) {
      console.error('Error verifying receipt:', error);
      res.status(500).json({
        valid: false,
        status: 'ERROR',
        message: `Verification failed: ${error.message}`,
        receipt: null
      });
    }
  }

  async getAllReceipts(req, res) {
    try {
      const page = parseInt(req.query.page) || 0;
      const size = parseInt(req.query.size) || 20;
      const sortBy = req.query.sortBy || 'createdAt';
      const sortDir = (req.query.sortDir || 'DESC').toUpperCase();

      const result = await receiptService.getAllReceipts(page, size, sortBy, sortDir);
      res.json(result);
    } catch (error) {
      console.error('Error getting receipts:', error);
      res.status(500).json({ error: error.message });
    }
  }

  async getReceiptsByUserId(req, res) {
    try {
      const { userId } = req.params;
      const receipts = await receiptService.getReceiptsByUserId(userId);
      res.json(receipts);
    } catch (error) {
      console.error('Error getting receipts by user:', error);
      res.status(500).json({ error: error.message });
    }
  }

  async getReceiptsByPlatform(req, res) {
    try {
      const { platform } = req.params;
      const page = parseInt(req.query.page) || 0;
      const size = parseInt(req.query.size) || 20;

      const result = await receiptService.getReceiptsByPlatform(platform, page, size);
      res.json(result);
    } catch (error) {
      console.error('Error getting receipts by platform:', error);
      res.status(500).json({ error: error.message });
    }
  }
}

module.exports = new ReceiptController();
