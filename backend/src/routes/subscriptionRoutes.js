const express = require('express');
const router = express.Router();
const subscriptionController = require('../controllers/subscriptionController');

// GET /api/subscriptions - Get all subscriptions with pagination
router.get('/', (req, res) => subscriptionController.getAllSubscriptions(req, res));

// GET /api/subscriptions/user/:userId - Get subscriptions by user ID
router.get('/user/:userId', (req, res) => subscriptionController.getSubscriptionsByUserId(req, res));

// GET /api/subscriptions/status/:status - Get subscriptions by status
router.get('/status/:status', (req, res) => subscriptionController.getSubscriptionsByStatus(req, res));

module.exports = router;
