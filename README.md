# Gmail Blocker

A simple app to cluster Gmail subscriptions and mass unsubscribe from unwanted emails.

## Setup

### Backend (Go)

1. Set up Gmail OAuth2 credentials:
   - Go to [Google Cloud Console](https://console.cloud.google.com/)
   - Create a new project or select existing
   - Enable Gmail API
   - Create OAuth2 credentials (Web application)
   - Add `http://localhost:3000/auth/callback` to authorized redirect URIs

2. Set environment variables:
   ```bash
   export GOOGLE_CLIENT_ID="your_client_id"
   export GOOGLE_CLIENT_SECRET="your_client_secret"
   ```

3. Run the backend:
   ```bash
   cd backend
   go mod tidy
   go run main.go
   ```

### Frontend (React)

1. Install dependencies and start:
   ```bash
   cd frontend
   npm install
   npm start
   ```

2. Open http://localhost:3000

## Features

- Gmail OAuth2 authentication
- Fetch emails from last N days
- Cluster emails by sender domain
- Bulk unsubscribe from selected clusters
- Minimal UI with basic functionality

## Note

You need to configure Gmail OAuth2 credentials in the Go backend for the authentication to work.