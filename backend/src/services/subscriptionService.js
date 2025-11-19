const { AppDataSource } = require('../config/database');
const { SubscriptionStatus } = require('../models/Subscription');

class SubscriptionService {
  getSubscriptionRepository() {
    return AppDataSource.getRepository('Subscription');
  }

  convertToResponse(subscription) {
    const now = new Date();
    const isActive = subscription.status === SubscriptionStatus.ACTIVE &&
      subscription.expirationDate &&
      subscription.expirationDate > now;

    return {
      id: subscription.id,
      userId: subscription.userId,
      productId: subscription.productId,
      platform: subscription.platform,
      status: subscription.status,
      startDate: subscription.startDate,
      expirationDate: subscription.expirationDate,
      cancelledDate: subscription.cancelledDate,
      autoRenewing: subscription.autoRenewing,
      isActive: isActive
    };
  }

  async getAllSubscriptions(page = 0, size = 20, sortBy = 'createdAt', sortDir = 'DESC') {
    const subscriptionRepo = this.getSubscriptionRepository();

    const [data, total] = await subscriptionRepo.findAndCount({
      order: { [sortBy]: sortDir },
      skip: page * size,
      take: size
    });

    return {
      content: data.map(sub => this.convertToResponse(sub)),
      totalElements: total,
      totalPages: Math.ceil(total / size),
      number: page,
      size: size
    };
  }

  async getSubscriptionsByUserId(userId) {
    const subscriptions = await this.getSubscriptionRepository().find({
      where: { userId },
      order: { createdAt: 'DESC' }
    });

    return subscriptions.map(sub => this.convertToResponse(sub));
  }

  async getSubscriptionsByStatus(status, page = 0, size = 20) {
    const subscriptionRepo = this.getSubscriptionRepository();

    const [data, total] = await subscriptionRepo.findAndCount({
      where: { status: status.toUpperCase() },
      order: { createdAt: 'DESC' },
      skip: page * size,
      take: size
    });

    return {
      content: data.map(sub => this.convertToResponse(sub)),
      totalElements: total,
      totalPages: Math.ceil(total / size),
      number: page,
      size: size
    };
  }
}

module.exports = new SubscriptionService();
