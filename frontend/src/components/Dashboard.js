import React, { useState, useEffect } from 'react';
import { getReceipts, getSubscriptions } from '../api/api';

function Dashboard() {
  const [stats, setStats] = useState({
    totalReceipts: 0,
    validReceipts: 0,
    appleReceipts: 0,
    googleReceipts: 0,
    totalSubscriptions: 0,
    activeSubscriptions: 0,
  });
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    loadData();
  }, []);

  const loadData = async () => {
    try {
      setLoading(true);
      const [receiptsRes, subscriptionsRes] = await Promise.all([
        getReceipts(0, 1000),
        getSubscriptions(0, 1000),
      ]);

      const receipts = receiptsRes.data.content || [];
      const subscriptions = subscriptionsRes.data.content || [];

      setStats({
        totalReceipts: receipts.length,
        validReceipts: receipts.filter(r => r.status === 'VALID').length,
        appleReceipts: receipts.filter(r => r.platform === 'APPLE').length,
        googleReceipts: receipts.filter(r => r.platform === 'GOOGLE').length,
        totalSubscriptions: subscriptions.length,
        activeSubscriptions: subscriptions.filter(s => s.isActive).length,
      });
    } catch (error) {
      console.error('Error loading dashboard data:', error);
    } finally {
      setLoading(false);
    }
  };

  if (loading) {
    return <div className="loading">Loading dashboard...</div>;
  }

  return (
    <div>
      <h2 className="card-title">Dashboard</h2>

      <div className="stats-grid">
        <div className="stat-card">
          <div className="stat-label">Total Receipts</div>
          <div className="stat-value">{stats.totalReceipts}</div>
        </div>

        <div className="stat-card">
          <div className="stat-label">Valid Receipts</div>
          <div className="stat-value">{stats.validReceipts}</div>
        </div>

        <div className="stat-card apple">
          <div className="stat-label">Apple Receipts</div>
          <div className="stat-value">{stats.appleReceipts}</div>
        </div>

        <div className="stat-card google">
          <div className="stat-label">Google Receipts</div>
          <div className="stat-value">{stats.googleReceipts}</div>
        </div>

        <div className="stat-card">
          <div className="stat-label">Total Subscriptions</div>
          <div className="stat-value">{stats.totalSubscriptions}</div>
        </div>

        <div className="stat-card">
          <div className="stat-label">Active Subscriptions</div>
          <div className="stat-value">{stats.activeSubscriptions}</div>
        </div>
      </div>

      <div className="card">
        <h3>Recent Activity</h3>
        <p style={{ color: '#666', marginTop: '1rem' }}>
          Navigate to Receipts or Subscriptions to view detailed information.
        </p>
      </div>
    </div>
  );
}

export default Dashboard;
