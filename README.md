# I'm OK - Backend Service

The "I'm OK" Backend is a Go-based service acting as a digital "dead man's switch". It allows users to set up a monitor that expects regular check-ins. If a check-in is missed, it automatically notifies a trusted contact/subscriber.

## Features
*   **Monitor Creation**: Users create a timer with a specified timeout (in hours).
*   **Email Notifications**:
    *   **Setup Link**: For the user to activate the monitor.
    *   **Check-in Only Link**: A secure "magic link" for quick check-ins (no login required).
    *   **Warning Emails**: Sent to the user when time is running out (4 hours remaining).
    *   **Alert Emails**: Sent to the subscriber if the user fails to check in.
*   **Secure**: Uses a shared `APP_SECRET` for creation and unique tokens for check-ins.

## Tech Stack
*   **Language**: Go (Golang)
*   **Framework**: Gin Web Framework
*   **Database**: Google Firestore (NoSQL)
*   **Email Provider**: SMTP (Gmail)
*   **Container**: Docker (Alpine Linux)

## Setup & Local Development

### 1. Prerequisites
*   Go 1.25+ installed.
*   Google Cloud Project with **Firestore** enabled.
*   Gmail account with an **App Password** (for sending emails).

### 2. Environment Variables
Create a `.env` file in the root directory:
```env
# Google Cloud
GOOGLE_CLOUD_PROJECT=your-project-id

# Security
APP_SECRET=your-chosen-secret-password-for-creation
APP_URL=http://localhost:8080
FRONTEND_URL=http://localhost:3000

# Email (Gmail SMTP)
EMAIL_USER=your-email@gmail.com
EMAIL_PASS=your-gmail-app-password
```

### 3. Database Connection
This backend connects to a named Firestore database called **`im-ok`**.
Ensure you have created a database with this name in your Google Cloud Console.

### 4. Running Locally
Authenticate your local machine with Google Cloud:
```bash
gcloud auth application-default login
```

Run the server:
```bash
go run main.go
```
The server will start at `http://localhost:8080`.

## API Endpoints

### `GET /`
Health check. Returns "I'm OK Backend is Running".

### `POST /api/setup`
Creates a new monitor.
**Headers**: `Content-Type: application/json`
**Body**:
```json
{
  "owner": "user@example.com",
  "subscriber": "friend@example.com",
  "hours": 24,
  "secret": "your-APP_SECRET"
}
```

### `GET /api/verify?id=...&token=...`
The "Magic Link" endpoint.
*   **First Click**: Activates a pending monitor.
*   **Subsequent Clicks**: Checks in and resets the timer.

### `POST /api/heartbeat`
Triggered by Cloud Scheduler (CRON). Checks all active monitors and sends warnings or alerts if timeouts are exceeded.

## Deployment (Google Cloud Run)

To deploy to Cloud Run:
```bash
gcloud run deploy im-ok-backend --source . --project=your-project-id --allow-unauthenticated
```
Ensure you set the environment variables in the Cloud Run console configuration.