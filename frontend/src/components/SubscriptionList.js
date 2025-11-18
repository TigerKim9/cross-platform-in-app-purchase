import React, { useState, useEffect } from 'react';
import { getSubscriptions } from '../api/api';

function SubscriptionList() {
  const [subscriptions, setSubscriptions] = useState([]);
  const [loading, setLoading] = useState(true);
  const [page, setPage] = useState(0);
  const [totalPages, setTotalPages] = useState(0);

  useEffect(() => {
    loadSubscriptions();
  }, [page]);

  const loadSubscriptions = async () => {
    try {
      setLoading(true);
      const response = await getSubscriptions(page, 20);
      setSubscriptions(response.data.content || []);
      setTotalPages(response.data.totalPages || 0);
    } catch (error) {
      console.error('Error loading subscriptions:', error);
    } finally {
      setLoading(false);
    }
  };

  const formatDate = (dateString) => {
    if (!dateString) return 'N/A';
    return new Date(dateString).toLocaleString();
  };

  if (loading) {
    return <div className="loading">Loading subscriptions...</div>;
  }

  return (
    <div className="card">
      <h2 className="card-title">Subscriptions</h2>

      {subscriptions.length === 0 ? (
        <div className="empty-state">No subscriptions found</div>
      ) : (
        <>
          <div style={{ overflowX: 'auto' }}>
            <table className="table">
              <thead>
                <tr>
                  <th>ID</th>
                  <th>User ID</th>
                  <th>Product ID</th>
                  <th>Platform</th>
                  <th>Status</th>
                  <th>Active</th>
                  <th>Auto Renewing</th>
                  <th>Start Date</th>
                  <th>Expiration Date</th>
                </tr>
              </thead>
              <tbody>
                {subscriptions.map((subscription) => (
                  <tr key={subscription.id}>
                    <td>{subscription.id}</td>
                    <td>{subscription.userId}</td>
                    <td>{subscription.productId}</td>
                    <td>
                      <span className={`badge ${subscription.platform.toLowerCase()}`}>
                        {subscription.platform}
                      </span>
                    </td>
                    <td>
                      <span className={`badge ${subscription.status.toLowerCase()}`}>
                        {subscription.status}
                      </span>
                    </td>
                    <td>
                      <span className={`badge ${subscription.isActive ? 'active' : 'expired'}`}>
                        {subscription.isActive ? 'Active' : 'Inactive'}
                      </span>
                    </td>
                    <td>{subscription.autoRenewing ? 'Yes' : 'No'}</td>
                    <td>{formatDate(subscription.startDate)}</td>
                    <td>{formatDate(subscription.expirationDate)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {totalPages > 1 && (
            <div className="pagination">
              <button
                onClick={() => setPage(Math.max(0, page - 1))}
                disabled={page === 0}
              >
                Previous
              </button>
              <span style={{ padding: '0.5rem 1rem' }}>
                Page {page + 1} of {totalPages}
              </span>
              <button
                onClick={() => setPage(Math.min(totalPages - 1, page + 1))}
                disabled={page >= totalPages - 1}
              >
                Next
              </button>
            </div>
          )}
        </>
      )}
    </div>
  );
}

export default SubscriptionList;
