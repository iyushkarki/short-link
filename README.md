# ShortLink 🔗

A powerful URL shortener built for performance. Blazing fast redirects, detailed analytics, and 100% open source.

## 🚀 Features

- **Blazing Fast**: Sub-5ms redirects using Redis caching.
- **Real-time Analytics**: Track clicks and usage instantly.
- **Modern UI**: Built with Next.js, Tailwind CSS, and Shadcn UI.
- **Scalable**: Go backend with PostgreSQL and Redis.
- **Docker Ready**: One-command setup with Docker Compose.

## � Project Structure

This project follows a monorepo structure:

- **`apps/api`**: Backend API built with Go (Golang).
  - Follows the **Standard Go Project Layout**.
  - `cmd/`: Entry points.
  - `internal/`: Private application code (Auth, Shortener, Analytics).
  - `router/`: HTTP route definitions.
- **`apps/web`**: Frontend application.
  - Built with **Next.js** (App Router) and \*\*React 19`.
  - Uses Server Actions for API communication.

## 🛠️ Tech Stack

- **Frontend**: Next.js, React 19, Tailwind CSS, Shadcn UI, Framer Motion.
- **Backend**: Go (Golang), Gin Framework, GORM.
- **Database**: PostgreSQL (Persistent storage).
- **Cache**: Redis (High-performance caching).
- **Infrastructure**: Docker, Docker Compose.

## 📦 Getting Started

### Prerequisites

- Docker & Docker Compose
- Node.js 20+ (for local frontend dev)
- Go 1.23+ (for local backend dev)

### Quick Start (Docker)

Run the entire stack with a single command:

```bash
docker-compose up --build
```

- **Frontend**: [http://localhost:3000](http://localhost:3000)
- **Backend API**: [http://localhost:4000](http://localhost:4000)
- **Swagger Docs**: [http://localhost:4000/swagger/index.html](http://localhost:4000/swagger/index.html)

### Local Development

#### 1. Backend (Go)

```bash
cd apps/api
cp .env.example .env
go mod download
make run
```

#### 2. Frontend (Next.js)

```bash
cd apps/web
cp .env.example .env.local
npm install
npm run dev
```

## 🔑 Configuration

Copy the example environment files and you're good to go:

```bash
cp apps/api/.env.example apps/api/.env
cp apps/web/.env.example apps/web/.env.local
```
