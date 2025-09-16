const API_BASE = 'http://localhost:8080';

class ApiService {
    async getAuthURL() {
        const response = await fetch(`${API_BASE}/auth/url`);
        return response.json();
    }

    async handleCallback(code) {
        const response = await fetch(`${API_BASE}/auth/callback`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({ code }),
        });
        return response.json();
    }

    async fetchEmails(userEmail, days = 7) {
        const response = await fetch(`${API_BASE}/emails/fetch`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({ userEmail, days }),
        });
        return response.json();
    }

    async getClusters() {
        const response = await fetch(`${API_BASE}/clusters`);
        return response.json();
    }

    async bulkUnsubscribe(clusterIds) {
        const response = await fetch(`${API_BASE}/unsubscribe`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({ clusterIds }),
        });
        return response.json();
    }
}

window.apiService = new ApiService();