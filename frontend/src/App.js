import React from 'react';
import { BrowserRouter as Router, Routes, Route, Link } from 'react-router-dom';
import './App.css';
import Dashboard from './components/Dashboard';
import ReceiptList from './components/ReceiptList';
import SubscriptionList from './components/SubscriptionList';
import VerifyReceipt from './components/VerifyReceipt';

function App() {
  return (
    <Router>
      <div className="App">
        <nav className="navbar">
          <div className="nav-container">
            <h1 className="nav-title">IAP Management</h1>
            <ul className="nav-menu">
              <li><Link to="/">Dashboard</Link></li>
              <li><Link to="/receipts">Receipts</Link></li>
              <li><Link to="/subscriptions">Subscriptions</Link></li>
              <li><Link to="/verify">Verify Receipt</Link></li>
            </ul>
          </div>
        </nav>

        <div className="main-content">
          <Routes>
            <Route path="/" element={<Dashboard />} />
            <Route path="/receipts" element={<ReceiptList />} />
            <Route path="/subscriptions" element={<SubscriptionList />} />
            <Route path="/verify" element={<VerifyReceipt />} />
          </Routes>
        </div>
      </div>
    </Router>
  );
}

export default App;
