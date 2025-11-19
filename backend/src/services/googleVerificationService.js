const { google } = require('googleapis');
const fs = require('fs');

class GoogleVerificationService {
  constructor() {
    this.androidPublisher = null;
    this.packageName = process.env.GOOGLE_PACKAGE_NAME || '';
  }

  async initializeClient() {
    if (this.androidPublisher) {
      return;
    }

    const keyPath = process.env.GOOGLE_SERVICE_ACCOUNT_KEY_PATH || '/config/google-service-account.json';

    try {
      const keyFile = JSON.parse(fs.readFileSync(keyPath, 'utf8'));

      const auth = new google.auth.GoogleAuth({
        credentials: keyFile,
        scopes: ['https://www.googleapis.com/auth/androidpublisher']
      });

      this.androidPublisher = google.androidpublisher({
        version: 'v3',
        auth: auth
      });
    } catch (error) {
      console.error('Failed to initialize Google API client:', error.message);
      throw new Error(`Google API initialization failed: ${error.message}`);
    }
  }

  async verifySubscription(subscriptionId, purchaseToken, packageName = null) {
    try {
      await this.initializeClient();

      const response = await this.androidPublisher.purchases.subscriptions.get({
        packageName: packageName || this.packageName,
        subscriptionId: subscriptionId,
        token: purchaseToken
      });

      const purchase = response.data;

      // Payment state: 0 = Payment pending, 1 = Payment received, 2 = Free trial, 3 = Pending deferred upgrade/downgrade
      const isValid = purchase.paymentState !== undefined;

      const purchaseDate = purchase.startTimeMillis
        ? new Date(parseInt(purchase.startTimeMillis))
        : null;

      const expirationDate = purchase.expiryTimeMillis
        ? new Date(parseInt(purchase.expiryTimeMillis))
        : null;

      return {
        valid: isValid,
        message: isValid ? 'Subscription is valid' : 'Subscription verification failed',
        productId: subscriptionId,
        purchaseToken: purchaseToken,
        orderId: purchase.orderId,
        purchaseDate: purchaseDate,
        expirationDate: expirationDate,
        autoRenewing: purchase.autoRenewing || false,
        isSubscription: true,
        rawResponse: JSON.stringify(purchase)
      };
    } catch (error) {
      return {
        valid: false,
        message: `Verification failed: ${error.message}`,
        productId: subscriptionId,
        purchaseToken: purchaseToken,
        orderId: null,
        purchaseDate: null,
        expirationDate: null,
        autoRenewing: null,
        isSubscription: true,
        rawResponse: null
      };
    }
  }

  async verifyProduct(productId, purchaseToken, packageName = null) {
    try {
      await this.initializeClient();

      const response = await this.androidPublisher.purchases.products.get({
        packageName: packageName || this.packageName,
        productId: productId,
        token: purchaseToken
      });

      const purchase = response.data;

      // Purchase state: 0 = Purchased, 1 = Canceled, 2 = Pending
      const isValid = purchase.purchaseState === 0;

      const purchaseDate = purchase.purchaseTimeMillis
        ? new Date(parseInt(purchase.purchaseTimeMillis))
        : null;

      return {
        valid: isValid,
        message: isValid ? 'Product purchase is valid' : 'Product purchase is not valid',
        productId: productId,
        purchaseToken: purchaseToken,
        orderId: purchase.orderId,
        purchaseDate: purchaseDate,
        expirationDate: null,
        autoRenewing: null,
        isSubscription: false,
        rawResponse: JSON.stringify(purchase)
      };
    } catch (error) {
      return {
        valid: false,
        message: `Verification failed: ${error.message}`,
        productId: productId,
        purchaseToken: purchaseToken,
        orderId: null,
        purchaseDate: null,
        expirationDate: null,
        autoRenewing: null,
        isSubscription: false,
        rawResponse: null
      };
    }
  }
}

module.exports = new GoogleVerificationService();
