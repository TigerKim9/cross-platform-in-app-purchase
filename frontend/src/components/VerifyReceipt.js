import React, { useState } from 'react';
import { verifyReceipt } from '../api/api';

function VerifyReceipt() {
  const [formData, setFormData] = useState({
    userId: '',
    receiptData: '',
    platform: 'APPLE',
    productId: '',
    subscriptionId: '',
    packageName: '',
  });
  const [result, setResult] = useState(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData(prev => ({
      ...prev,
      [name]: value,
    }));
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setLoading(true);
    setError(null);
    setResult(null);

    try {
      const response = await verifyReceipt(formData);
      setResult(response.data);
    } catch (err) {
      setError(err.response?.data?.message || 'Failed to verify receipt');
    } finally {
      setLoading(false);
    }
  };

  const isGooglePlatform = formData.platform === 'GOOGLE';

  return (
    <div className="card">
      <h2 className="card-title">Verify Receipt</h2>

      <form onSubmit={handleSubmit}>
        <div className="form-group">
          <label className="form-label">User ID *</label>
          <input
            type="text"
            name="userId"
            className="form-input"
            value={formData.userId}
            onChange={handleChange}
            required
            placeholder="Enter user ID"
          />
        </div>

        <div className="form-group">
          <label className="form-label">Platform *</label>
          <select
            name="platform"
            className="form-select"
            value={formData.platform}
            onChange={handleChange}
            required
          >
            <option value="APPLE">Apple App Store</option>
            <option value="GOOGLE">Google Play Store</option>
          </select>
        </div>

        <div className="form-group">
          <label className="form-label">
            {isGooglePlatform ? 'Purchase Token *' : 'Receipt Data *'}
          </label>
          <textarea
            name="receiptData"
            className="form-textarea"
            value={formData.receiptData}
            onChange={handleChange}
            required
            placeholder={
              isGooglePlatform
                ? 'Enter Google Play purchase token'
                : 'Enter Apple receipt data (base64)'
            }
          />
        </div>

        {isGooglePlatform && (
          <>
            <div className="form-group">
              <label className="form-label">Package Name</label>
              <input
                type="text"
                name="packageName"
                className="form-input"
                value={formData.packageName}
                onChange={handleChange}
                placeholder="com.example.app"
              />
            </div>

            <div className="form-group">
              <label className="form-label">Product ID</label>
              <input
                type="text"
                name="productId"
                className="form-input"
                value={formData.productId}
                onChange={handleChange}
                placeholder="For one-time purchases"
              />
            </div>

            <div className="form-group">
              <label className="form-label">Subscription ID</label>
              <input
                type="text"
                name="subscriptionId"
                className="form-input"
                value={formData.subscriptionId}
                onChange={handleChange}
                placeholder="For subscriptions"
              />
            </div>
          </>
        )}

        {!isGooglePlatform && (
          <div className="form-group">
            <label className="form-label">Product ID (Optional)</label>
            <input
              type="text"
              name="productId"
              className="form-input"
              value={formData.productId}
              onChange={handleChange}
              placeholder="com.example.product"
            />
          </div>
        )}

        <button type="submit" className="btn btn-primary" disabled={loading}>
          {loading ? 'Verifying...' : 'Verify Receipt'}
        </button>
      </form>

      {error && (
        <div className="alert alert-error" style={{ marginTop: '1.5rem' }}>
          {error}
        </div>
      )}

      {result && (
        <div style={{ marginTop: '2rem' }}>
          <h3 style={{ marginBottom: '1rem' }}>Verification Result</h3>
          <div className={`alert ${result.valid ? 'alert-success' : 'alert-error'}`}>
            <strong>Status:</strong> {result.status} - {result.message}
          </div>

          {result.receipt && (
            <div style={{ marginTop: '1rem' }}>
              <table className="table">
                <tbody>
                  <tr>
                    <td><strong>Receipt ID</strong></td>
                    <td>{result.receipt.id}</td>
                  </tr>
                  <tr>
                    <td><strong>Transaction ID</strong></td>
                    <td style={{ fontFamily: 'monospace', fontSize: '0.875rem' }}>
                      {result.receipt.transactionId}
                    </td>
                  </tr>
                  <tr>
                    <td><strong>Product ID</strong></td>
                    <td>{result.receipt.productId}</td>
                  </tr>
                  <tr>
                    <td><strong>Platform</strong></td>
                    <td>
                      <span className={`badge ${result.receipt.platform.toLowerCase()}`}>
                        {result.receipt.platform}
                      </span>
                    </td>
                  </tr>
                  <tr>
                    <td><strong>Purchase Date</strong></td>
                    <td>
                      {result.receipt.purchaseDate
                        ? new Date(result.receipt.purchaseDate).toLocaleString()
                        : 'N/A'}
                    </td>
                  </tr>
                  {result.receipt.expirationDate && (
                    <tr>
                      <td><strong>Expiration Date</strong></td>
                      <td>
                        {new Date(result.receipt.expirationDate).toLocaleString()}
                      </td>
                    </tr>
                  )}
                  <tr>
                    <td><strong>Is Subscription</strong></td>
                    <td>{result.receipt.isSubscription ? 'Yes' : 'No'}</td>
                  </tr>
                  {result.receipt.autoRenewing !== null && (
                    <tr>
                      <td><strong>Auto Renewing</strong></td>
                      <td>{result.receipt.autoRenewing ? 'Yes' : 'No'}</td>
                    </tr>
                  )}
                </tbody>
              </table>
            </div>
          )}
        </div>
      )}
    </div>
  );
}

export default VerifyReceipt;
