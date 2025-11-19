const { AppDataSource } = require('../config/database');
const { Receipt, Platform, ReceiptStatus } = require('../models/Receipt');
const { Subscription, SubscriptionStatus } = require('../models/Subscription');
const appleVerificationService = require('./appleVerificationService');
const googleVerificationService = require('./googleVerificationService');

class ReceiptService {
  getReceiptRepository() {
    return AppDataSource.getRepository('Receipt');
  }

  getSubscriptionRepository() {
    return AppDataSource.getRepository('Subscription');
  }

  async verifyReceipt(request) {
    const platform = request.platform.toUpperCase();

    if (platform === Platform.APPLE) {
      return this.verifyAppleReceipt(request);
    } else if (platform === Platform.GOOGLE) {
      return this.verifyGoogleReceipt(request);
    } else {
      return {
        valid: false,
        status: 'INVALID',
        message: 'Invalid platform. Must be APPLE or GOOGLE',
        receipt: null
      };
    }
  }

  async verifyAppleReceipt(request) {
    const result = await appleVerificationService.verifyReceipt(request.receiptData);

    // Create receipt entity
    const receipt = {
      userId: request.userId,
      transactionId: result.transactionId || `apple_${Date.now()}`,
      productId: result.productId || request.productId || 'unknown',
      platform: Platform.APPLE,
      status: result.valid ? ReceiptStatus.VALID : ReceiptStatus.INVALID,
      receiptData: request.receiptData,
      verificationResponse: result.rawResponse,
      purchaseDate: result.purchaseDate,
      expirationDate: result.expirationDate
    };

    // Save receipt
    const savedReceipt = await this.getReceiptRepository().save(receipt);

    // Update subscription if valid and has expiration date
    if (result.valid && result.expirationDate) {
      await this.updateSubscription(
        request.userId,
        result.productId || request.productId,
        Platform.APPLE,
        result.purchaseDate,
        result.expirationDate,
        result.autoRenewing
      );
    }

    return {
      valid: result.valid,
      status: result.valid ? 'VALID' : 'INVALID',
      message: result.message,
      receipt: {
        id: savedReceipt.id,
        transactionId: savedReceipt.transactionId,
        productId: savedReceipt.productId,
        platform: savedReceipt.platform,
        purchaseDate: savedReceipt.purchaseDate,
        expirationDate: savedReceipt.expirationDate,
        isSubscription: result.expirationDate !== null,
        autoRenewing: result.autoRenewing
      }
    };
  }

  async verifyGoogleReceipt(request) {
    let result;

    // Determine if subscription or product
    if (request.subscriptionId) {
      result = await googleVerificationService.verifySubscription(
        request.subscriptionId,
        request.receiptData,
        request.packageName
      );
    } else {
      result = await googleVerificationService.verifyProduct(
        request.productId,
        request.receiptData,
        request.packageName
      );
    }

    // Create receipt entity
    const receipt = {
      userId: request.userId,
      transactionId: result.orderId || `google_${Date.now()}`,
      productId: result.productId || request.productId || 'unknown',
      platform: Platform.GOOGLE,
      status: result.valid ? ReceiptStatus.VALID : ReceiptStatus.INVALID,
      receiptData: request.receiptData,
      verificationResponse: result.rawResponse,
      purchaseDate: result.purchaseDate,
      expirationDate: result.expirationDate
    };

    // Save receipt
    const savedReceipt = await this.getReceiptRepository().save(receipt);

    // Update subscription if valid subscription
    if (result.valid && result.isSubscription && result.expirationDate) {
      await this.updateSubscription(
        request.userId,
        result.productId,
        Platform.GOOGLE,
        result.purchaseDate,
        result.expirationDate,
        result.autoRenewing
      );
    }

    return {
      valid: result.valid,
      status: result.valid ? 'VALID' : 'INVALID',
      message: result.message,
      receipt: {
        id: savedReceipt.id,
        transactionId: savedReceipt.transactionId,
        productId: savedReceipt.productId,
        platform: savedReceipt.platform,
        purchaseDate: savedReceipt.purchaseDate,
        expirationDate: savedReceipt.expirationDate,
        isSubscription: result.isSubscription,
        autoRenewing: result.autoRenewing
      }
    };
  }

  async updateSubscription(userId, productId, platform, startDate, expirationDate, autoRenewing) {
    const subscriptionRepo = this.getSubscriptionRepository();

    // Find existing subscription
    let subscription = await subscriptionRepo.findOne({
      where: { userId, productId }
    });

    const now = new Date();
    let status = SubscriptionStatus.ACTIVE;
    if (expirationDate && expirationDate <= now) {
      status = SubscriptionStatus.EXPIRED;
    }

    if (subscription) {
      // Update existing subscription
      subscription.platform = platform;
      subscription.status = status;
      subscription.startDate = startDate || subscription.startDate;
      subscription.expirationDate = expirationDate;
      subscription.autoRenewing = autoRenewing;
    } else {
      // Create new subscription
      subscription = {
        userId,
        productId,
        platform,
        status,
        startDate,
        expirationDate,
        autoRenewing,
        cancelledDate: null
      };
    }

    await subscriptionRepo.save(subscription);
  }

  async getAllReceipts(page = 0, size = 20, sortBy = 'createdAt', sortDir = 'DESC') {
    const receiptRepo = this.getReceiptRepository();

    const [data, total] = await receiptRepo.findAndCount({
      order: { [sortBy]: sortDir },
      skip: page * size,
      take: size
    });

    return {
      content: data,
      totalElements: total,
      totalPages: Math.ceil(total / size),
      number: page,
      size: size
    };
  }

  async getReceiptsByUserId(userId) {
    return this.getReceiptRepository().find({
      where: { userId },
      order: { createdAt: 'DESC' }
    });
  }

  async getReceiptsByPlatform(platform, page = 0, size = 20) {
    const receiptRepo = this.getReceiptRepository();

    const [data, total] = await receiptRepo.findAndCount({
      where: { platform: platform.toUpperCase() },
      order: { createdAt: 'DESC' },
      skip: page * size,
      take: size
    });

    return {
      content: data,
      totalElements: total,
      totalPages: Math.ceil(total / size),
      number: page,
      size: size
    };
  }
}

module.exports = new ReceiptService();
