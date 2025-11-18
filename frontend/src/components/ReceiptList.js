import React, { useState, useEffect } from 'react';
import { getReceipts } from '../api/api';

function ReceiptList() {
  const [receipts, setReceipts] = useState([]);
  const [loading, setLoading] = useState(true);
  const [page, setPage] = useState(0);
  const [totalPages, setTotalPages] = useState(0);

  useEffect(() => {
    loadReceipts();
  }, [page]);

  const loadReceipts = async () => {
    try {
      setLoading(true);
      const response = await getReceipts(page, 20);
      setReceipts(response.data.content || []);
      setTotalPages(response.data.totalPages || 0);
    } catch (error) {
      console.error('Error loading receipts:', error);
    } finally {
      setLoading(false);
    }
  };

  const formatDate = (dateString) => {
    if (!dateString) return 'N/A';
    return new Date(dateString).toLocaleString();
  };

  if (loading) {
    return <div className="loading">Loading receipts...</div>;
  }

  return (
    <div className="card">
      <h2 className="card-title">Receipts</h2>

      {receipts.length === 0 ? (
        <div className="empty-state">No receipts found</div>
      ) : (
        <>
          <div style={{ overflowX: 'auto' }}>
            <table className="table">
              <thead>
                <tr>
                  <th>ID</th>
                  <th>User ID</th>
                  <th>Transaction ID</th>
                  <th>Product ID</th>
                  <th>Platform</th>
                  <th>Status</th>
                  <th>Purchase Date</th>
                  <th>Expiration Date</th>
                </tr>
              </thead>
              <tbody>
                {receipts.map((receipt) => (
                  <tr key={receipt.id}>
                    <td>{receipt.id}</td>
                    <td>{receipt.userId}</td>
                    <td style={{ fontSize: '0.875rem', fontFamily: 'monospace' }}>
                      {receipt.transactionId?.substring(0, 20)}...
                    </td>
                    <td>{receipt.productId}</td>
                    <td>
                      <span className={`badge ${receipt.platform.toLowerCase()}`}>
                        {receipt.platform}
                      </span>
                    </td>
                    <td>
                      <span className={`badge ${receipt.status.toLowerCase()}`}>
                        {receipt.status}
                      </span>
                    </td>
                    <td>{formatDate(receipt.purchaseDate)}</td>
                    <td>{formatDate(receipt.expirationDate)}</td>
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

export default ReceiptList;
