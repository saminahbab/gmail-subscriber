# Gmail OAuth2 Setup Guide

## Step 1: Create OAuth2 Credentials

1. **Go to [Google Cloud Console](https://console.cloud.google.com/)**
2. **Select your project** (`personal-data-301511`)
3. **Navigate to: APIs & Services > Credentials**
4. **Click "Create Credentials" > "OAuth 2.0 Client ID"**
5. **Application type: Web application**
6. **Name: Gmail Blocker** (or any name you prefer)
7. **Authorized redirect URIs: Add `http://localhost:3000/auth/callback`**
8. **Click "Create"**

## Step 2: Enable Gmail API

1. **In the same project, go to: APIs & Services > Library**
2. **Search for "Gmail API"**
3. **Click on Gmail API and click "Enable"**

## Step 3: Configure Environment Variables

After creating the OAuth2 client, you'll get a Client ID and Client Secret.

**Option A: Export in terminal**
```bash
export GOOGLE_CLIENT_ID="your-client-id.googleusercontent.com"
export GOOGLE_CLIENT_SECRET="your-client-secret"
```

**Option B: Create .env file**
```bash
# backend/.env
GOOGLE_CLIENT_ID=your-client-id.googleusercontent.com
GOOGLE_CLIENT_SECRET=your-client-secret
```

## Step 4: Restart Backend

```bash
cd backend
go run main.go
```

You should no longer see the warning messages about missing credentials.

## OAuth2 Flow

1. **User clicks "Login with Gmail"** → Frontend requests auth URL from backend
2. **Backend generates Google OAuth URL** → User redirected to Google
3. **User grants permissions** → Google redirects back with auth code
4. **Frontend sends code to backend** → Backend exchanges code for access token
5. **Backend can now access user's Gmail** → Fetch and cluster emails

## Test the Flow

Once configured, visit `http://localhost:3000` and click "Login with Gmail" to test the complete OAuth2 flow.