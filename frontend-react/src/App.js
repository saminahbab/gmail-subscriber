import React, { useState, useEffect } from 'react';
import { GoogleOAuthProvider, GoogleLogin, googleLogout } from '@react-oauth/google';
import './App.css';

const CLIENT_ID = process.env.REACT_APP_GOOGLE_CLIENT_ID || "your-client-id-here";
const API_BASE = 'http://localhost:8080';

function App() {
  const [user, setUser] = useState(null);
  const [clusters, setClusters] = useState([]);
  const [loading, setLoading] = useState(false);
  const [selectedClusters, setSelectedClusters] = useState(new Set());

  useEffect(() => {
    // Check for stored user data
    const storedUser = sessionStorage.getItem('user');
    if (storedUser) {
      try {
        const userData = JSON.parse(storedUser);
        setUser(userData);
      } catch (err) {
        console.error('Error parsing stored user data:', err);
        sessionStorage.removeItem('user');
      }
    }
  }, []);

  const handleLoginSuccess = async (credentialResponse) => {
    try {
      console.log('Login success:', credentialResponse);
      const user = {
        token: credentialResponse.credential,
        // Decode the JWT to get user info (in production, do this server-side)
        email: JSON.parse(atob(credentialResponse.credential.split('.')[1])).email
      };
      console.log('User data:', user);
      setUser(user);
      sessionStorage.setItem('user', JSON.stringify(user));
    } catch (err) {
      console.error('Login processing failed:', err);
    }
  };

  const handleLogout = () => {
    googleLogout();
    setUser(null);
    setClusters([]);
    setSelectedClusters(new Set());
    sessionStorage.removeItem('user');
  };

  const fetchEmails = async (days = 7) => {
    if (!user) return;

    try {
      setLoading(true);
      const response = await fetch(`${API_BASE}/emails/fetch`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${user.token}`
        },
        body: JSON.stringify({ userEmail: user.email, days })
      });
      const data = await response.json();
      setClusters(data.clusters || []);
    } catch (err) {
      console.error('Failed to fetch emails:', err);
    } finally {
      setLoading(false);
    }
  };

  const bulkUnsubscribe = async () => {
    if (selectedClusters.size === 0) return;

    try {
      setLoading(true);
      const response = await fetch(`${API_BASE}/unsubscribe`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${user.token}`
        },
        body: JSON.stringify({ clusterIds: Array.from(selectedClusters) })
      });
      const result = await response.json();
      alert(`Success: ${result.success?.length || 0}, Failed: ${result.failed?.length || 0}`);
      setSelectedClusters(new Set());
    } catch (err) {
      console.error('Bulk unsubscribe failed:', err);
    } finally {
      setLoading(false);
    }
  };

  const toggleCluster = (clusterId) => {
    const newSelected = new Set(selectedClusters);
    if (newSelected.has(clusterId)) {
      newSelected.delete(clusterId);
    } else {
      newSelected.add(clusterId);
    }
    setSelectedClusters(newSelected);
  };

  if (!user) {
    return (
      <div className="App">
        <header className="App-header">
          <h1>Gmail Blocker</h1>
          <p>Cluster your emails and mass unsubscribe from unwanted subscriptions</p>
          <GoogleOAuthProvider clientId={CLIENT_ID}>
            <GoogleLogin
              onSuccess={handleLoginSuccess}
              onError={(error) => {
                console.log('Login Failed:', error);
                alert('Login failed: ' + JSON.stringify(error));
              }}
              useOneTap={false}
              auto_select={false}
              scope="https://www.googleapis.com/auth/gmail.readonly https://www.googleapis.com/auth/gmail.modify"
              flow="auth-code"
            />
          </GoogleOAuthProvider>
          <p>If button doesn't appear, check console for errors</p>
        </header>
      </div>
    );
  }

  return (
    <GoogleOAuthProvider clientId={CLIENT_ID}>
      <div className="App">
        <header className="App-header">
          <h1>Gmail Blocker</h1>
          <p>Welcome, {user.email}</p>
          <button onClick={handleLogout}>Logout</button>
        </header>

        <main style={{ padding: '20px', maxWidth: '800px', margin: '0 auto' }}>
          <div style={{ marginBottom: '20px' }}>
            <label>
              Days to scan:
              <input type="number" defaultValue="7" min="1" max="30" id="days-input" style={{ marginLeft: '10px', marginRight: '10px' }} />
            </label>
            <button
              onClick={() => fetchEmails(parseInt(document.getElementById('days-input').value) || 7)}
              disabled={loading}
            >
              {loading ? 'Fetching...' : 'Fetch Emails'}
            </button>
          </div>

          {clusters.length > 0 && (
            <div>
              <h3>Email Subscriptions ({clusters.length} clusters)</h3>
              <button
                onClick={bulkUnsubscribe}
                disabled={selectedClusters.size === 0 || loading}
                style={{ marginBottom: '20px' }}
              >
                Unsubscribe from {selectedClusters.size} selected
              </button>

              <div style={{ display: 'grid', gap: '10px' }}>
                {clusters.map(cluster => (
                  <div key={cluster.id} style={{ border: '1px solid #ccc', padding: '10px', borderRadius: '5px' }}>
                    <label style={{ display: 'flex', alignItems: 'center', gap: '10px' }}>
                      <input
                        type="checkbox"
                        checked={selectedClusters.has(cluster.id)}
                        onChange={() => toggleCluster(cluster.id)}
                        disabled={!cluster.canUnsubscribe}
                      />
                      <div>
                        <strong>{cluster.name}</strong>
                        <div>Domain: {cluster.domain}</div>
                        <div>Emails: {cluster.count}</div>
                        <div>Can unsubscribe: {cluster.canUnsubscribe ? 'Yes' : 'No'}</div>
                      </div>
                    </label>
                  </div>
                ))}
              </div>
            </div>
          )}
        </main>
      </div>
    </GoogleOAuthProvider>
  );
}

export default App;
