const { EntitySchema } = require('typeorm');

const SubscriptionStatus = {
  ACTIVE: 'ACTIVE',
  EXPIRED: 'EXPIRED',
  CANCELLED: 'CANCELLED',
  GRACE_PERIOD: 'GRACE_PERIOD',
  BILLING_RETRY: 'BILLING_RETRY'
};

const Subscription = new EntitySchema({
  name: 'Subscription',
  tableName: 'subscriptions',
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
    startDate: {
      name: 'start_date',
      type: 'timestamp',
      nullable: true
    },
    expirationDate: {
      name: 'expiration_date',
      type: 'timestamp',
      nullable: true
    },
    cancelledDate: {
      name: 'cancelled_date',
      type: 'timestamp',
      nullable: true
    },
    autoRenewing: {
      name: 'auto_renewing',
      type: 'boolean',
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
      name: 'idx_subscription_user_id',
      columns: ['userId']
    },
    {
      name: 'idx_subscription_product_id',
      columns: ['productId']
    }
  ],
  uniques: [
    {
      name: 'unique_user_product',
      columns: ['userId', 'productId']
    }
  ]
});

module.exports = {
  Subscription,
  SubscriptionStatus
};
