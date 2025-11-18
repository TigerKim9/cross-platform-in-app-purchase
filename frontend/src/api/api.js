import axios from 'axios';

const API_BASE_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080/api';

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

export const verifyReceipt = (data) => {
  return api.post('/receipts/verify', data);
};

export const getReceipts = (page = 0, size = 20, sortBy = 'createdAt', sortDir = 'DESC') => {
  return api.get('/receipts', {
    params: { page, size, sortBy, sortDir },
  });
};

export const getReceiptsByUserId = (userId) => {
  return api.get(`/receipts/user/${userId}`);
};

export const getReceiptsByPlatform = (platform, page = 0, size = 20) => {
  return api.get(`/receipts/platform/${platform}`, {
    params: { page, size },
  });
};

export const getSubscriptions = (page = 0, size = 20, sortBy = 'createdAt', sortDir = 'DESC') => {
  return api.get('/subscriptions', {
    params: { page, size, sortBy, sortDir },
  });
};

export const getSubscriptionsByUserId = (userId) => {
  return api.get(`/subscriptions/user/${userId}`);
};

export const getSubscriptionsByStatus = (status, page = 0, size = 20) => {
  return api.get(`/subscriptions/status/${status}`, {
    params: { page, size },
  });
};

export default api;
