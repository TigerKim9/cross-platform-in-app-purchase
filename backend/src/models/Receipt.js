const { EntitySchema } = require('typeorm');

const Platform = {
  APPLE: 'APPLE',
  GOOGLE: 'GOOGLE'
};

const ReceiptStatus = {
  PENDING: 'PENDING',
  VALID: 'VALID',
  INVALID: 'INVALID',
  EXPIRED: 'EXPIRED',
  REFUNDED: 'REFUNDED'
};

const Receipt = new EntitySchema({
  name: 'Receipt',
  tableName: 'receipts',
  columns: {
    id: {
      primary: true,
      type: 'bigint',
      generated: 'increment'
    },
    userId: {
      name: 'user_id',
      type: 'varchar',
      length: 255,
      nullable: false
    },
    transactionId: {
      name: 'transaction_id',
      type: 'varchar',
      length: 255,
      nullable: false
    },
    productId: {
      name: 'product_id',
      type: 'varchar',
      length: 255,
      nullable: false
    },
    platform: {
      type: 'varchar',
      length: 50,
      nullable: false
    },
    status: {
      type: 'varchar',
      length: 50,
      nullable: false
    },
    receiptData: {
      name: 'receipt_data',
      type: 'text',
      nullable: true
    },
    verificationResponse: {
      name: 'verification_response',
      type: 'text',
      nullable: true
    },
    purchaseDate: {
      name: 'purchase_date',
      type: 'timestamp',
      nullable: true
    },
    expirationDate: {
      name: 'expiration_date',
      type: 'timestamp',
      nullable: true
    },
    createdAt: {
      name: 'created_at',
      type: 'timestamp',
      createDate: true
    },
    updatedAt: {
      name: 'updated_at',
      type: 'timestamp',
      updateDate: true
    }
  },
  indices: [
    {
      name: 'idx_user_id',
      columns: ['userId']
    },
    {
      name: 'idx_transaction_id',
      columns: ['transactionId']
    }
  ]
});

module.exports = {
  Receipt,
  Platform,
  ReceiptStatus
};
