# Drawing Tool

This repository contains a full-stack drawing webapp.

## Backend

- Go backend serving REST APIs at `http://localhost:8080`
- Uses Postgres for user and drawing storage
- Configuration is loaded from `DATABASE_URL` and `JWT_SECRET`

Create a `.env` file from `backend/.env.example` before running.

## Frontend

- Next.js frontend in `frontend`
- Canvas-based drawing editor with color, brush sizes, save, and share support

## Run

1. Start the backend:
   ```powershell
   cd backend
   go run .
   ```

2. Start the frontend:
   ```powershell
   cd frontend
   npm install
   npm run dev
   ```

Then open `http://localhost:3000` in your browser.
