const axios = require('axios');

const APPLE_PRODUCTION_URL = 'https://buy.itunes.apple.com/verifyReceipt';
const APPLE_SANDBOX_URL = 'https://sandbox.itunes.apple.com/verifyReceipt';

class AppleVerificationService {
  constructor() {
    this.sharedSecret = process.env.APPLE_SHARED_SECRET || '';
  }

  async verifyReceipt(receiptData) {
    try {
      // Try production first
      let result = await this.callAppleAPI(APPLE_PRODUCTION_URL, receiptData);

      // If sandbox receipt, retry with sandbox URL (status 21007)
      if (result.status === 21007) {
        result = await this.callAppleAPI(APPLE_SANDBOX_URL, receiptData);
      }

      return this.parseResponse(result);
    } catch (error) {
      return {
        valid: false,
        status: -1,
        message: `Verification failed: ${error.message}`,
        transactionId: null,
        originalTransactionId: null,
        productId: null,
        purchaseDate: null,
        expirationDate: null,
        autoRenewing: null,
        rawResponse: null
      };
    }
  }

  async callAppleAPI(url, receiptData) {
    const requestBody = {
      'receipt-data': receiptData,
      'password': this.sharedSecret,
      'exclude-old-transactions': true
    };

    const response = await axios.post(url, requestBody, {
      headers: { 'Content-Type': 'application/json' }
    });

    return response.data;
  }

  parseResponse(response) {
    const status = response.status;
    const rawResponse = JSON.stringify(response);

    if (status !== 0) {
      return {
        valid: false,
        status: status,
        message: this.getStatusMessage(status),
        transactionId: null,
        originalTransactionId: null,
        productId: null,
        purchaseDate: null,
        expirationDate: null,
        autoRenewing: null,
        rawResponse: rawResponse
      };
    }

    // Get the latest receipt info
    let latestReceipt = null;

    if (response.latest_receipt_info && response.latest_receipt_info.length > 0) {
      // For subscriptions
      latestReceipt = response.latest_receipt_info[response.latest_receipt_info.length - 1];
    } else if (response.receipt && response.receipt.in_app && response.receipt.in_app.length > 0) {
      // For one-time purchases
      latestReceipt = response.receipt.in_app[response.receipt.in_app.length - 1];
    }

    if (!latestReceipt) {
      return {
        valid: false,
        status: status,
        message: 'No purchase found in receipt',
        transactionId: null,
        originalTransactionId: null,
        productId: null,
        purchaseDate: null,
        expirationDate: null,
        autoRenewing: null,
        rawResponse: rawResponse
      };
    }

    // Parse dates
    const purchaseDate = latestReceipt.purchase_date_ms
      ? new Date(parseInt(latestReceipt.purchase_date_ms))
      : null;

    const expirationDate = latestReceipt.expires_date_ms
      ? new Date(parseInt(latestReceipt.expires_date_ms))
      : null;

    // Check auto-renew status from pending_renewal_info
    let autoRenewing = null;
    if (response.pending_renewal_info && response.pending_renewal_info.length > 0) {
      const renewal = response.pending_renewal_info.find(
        r => r.product_id === latestReceipt.product_id
      );
      if (renewal) {
        autoRenewing = renewal.auto_renew_status === '1';
      }
    }

    return {
      valid: true,
      status: status,
      message: 'Receipt is valid',
      transactionId: latestReceipt.transaction_id,
      originalTransactionId: latestReceipt.original_transaction_id,
      productId: latestReceipt.product_id,
      purchaseDate: purchaseDate,
      expirationDate: expirationDate,
      autoRenewing: autoRenewing,
      rawResponse: rawResponse
    };
  }

  getStatusMessage(status) {
    const messages = {
      0: 'Valid',
      21000: 'The App Store could not read the JSON object you provided',
      21002: 'The data in the receipt-data property was malformed or missing',
      21003: 'The receipt could not be authenticated',
      21004: 'The shared secret you provided does not match the shared secret on file',
      21005: 'The receipt server is not currently available',
      21006: 'This receipt is valid but the subscription has expired',
      21007: 'This receipt is from the test environment',
      21008: 'This receipt is from the production environment',
      21010: 'This receipt could not be authorized'
    };
    return messages[status] || `Unknown status: ${status}`;
  }
}

module.exports = new AppleVerificationService();
