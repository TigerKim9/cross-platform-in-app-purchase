const subscriptionService = require('../services/subscriptionService');

class SubscriptionController {
  async getAllSubscriptions(req, res) {
    try {
      const page = parseInt(req.query.page) || 0;
      const size = parseInt(req.query.size) || 20;
      const sortBy = req.query.sortBy || 'createdAt';
      const sortDir = (req.query.sortDir || 'DESC').toUpperCase();

      const result = await subscriptionService.getAllSubscriptions(page, size, sortBy, sortDir);
      res.json(result);
    } catch (error) {
      console.error('Error getting subscriptions:', error);
      res.status(500).json({ error: error.message });
    }
  }

  async getSubscriptionsByUserId(req, res) {
    try {
      const { userId } = req.params;
      const subscriptions = await subscriptionService.getSubscriptionsByUserId(userId);
      res.json(subscriptions);
    } catch (error) {
      console.error('Error getting subscriptions by user:', error);
      res.status(500).json({ error: error.message });
    }
  }

  async getSubscriptionsByStatus(req, res) {
    try {
      const { status } = req.params;
      const page = parseInt(req.query.page) || 0;
      const size = parseInt(req.query.size) || 20;

      const result = await subscriptionService.getSubscriptionsByStatus(status, page, size);
      res.json(result);
    } catch (error) {
      console.error('Error getting subscriptions by status:', error);
      res.status(500).json({ error: error.message });
    }
  }
}

module.exports = new SubscriptionController();
