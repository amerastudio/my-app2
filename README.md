<<<<<<< HEAD
# my-app
=======
# My App - Full-Stack Multi-Platform Application

Modern full-stack application dengan Go backend, React web frontend, dan native mobile apps.

## 🏗️ Architecture

- **Backend**: Go + Fiber + Prisma + PostgreSQL + Redis
- **Web**: Next.js 15 + React + TanStack Query + Zustand + Shadcn/ui
- **Mobile**: Kotlin (Android) + Swift (iOS)
- **Monorepo**: Turborepo + pnpm

## 📁 Project Structure

```
my-app/
├── apps/
│   ├── web/                 # Next.js 15 web app
│   ├── android/             # Android Kotlin app
│   └── ios/                 # iOS Swift app
├── packages/
│   ├── api-client/          # Shared API types & clients
│   ├── database/            # Prisma schema & generated client
│   └── shared-utils/        # Shared utilities
├── backend/                 # Go backend server
├── package.json
├── turbo.json
└── pnpm-workspace.yaml
```

## 🚀 Quick Start

### Prerequisites

- Node.js 18+
- pnpm 8+
- Go 1.21+
- Docker & Docker Compose
- PostgreSQL (or use Docker)

### Setup

1. **Install dependencies**
   ```bash
   pnpm install
   ```

2. **Setup environment variables**
   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

3. **Start database**
   ```bash
   pnpm docker:up
   ```

4. **Generate Prisma client**
   ```bash
   pnpm prisma:generate
   ```

5. **Run database migrations**
   ```bash
   pnpm prisma:migrate
   ```

6. **Start development servers**
   ```bash
   # Terminal 1: Backend
   pnpm backend:dev
   
   # Terminal 2: Web frontend
   pnpm dev
   ```

## 🛠️ Development Commands

### General
- `pnpm dev` - Start all development servers
- `pnpm build` - Build all packages
- `pnpm lint` - Lint all packages
- `pnpm test` - Run all tests
- `pnpm clean` - Clean all build artifacts

### Backend (Go)
- `pnpm backend:dev` - Start Go server in development
- `pnpm backend:build` - Build Go binary

### Database
- `pnpm prisma:generate` - Generate Prisma client
- `pnpm prisma:migrate` - Run database migrations
- `pnpm prisma:studio` - Open Prisma Studio

### Docker
- `pnpm docker:up` - Start PostgreSQL & Redis
- `pnpm docker:down` - Stop containers
- `pnpm docker:logs` - View container logs

## 🔧 Tech Stack Details

### Backend (Go)
- **Framework**: Fiber (Express-like for Go)
- **Database**: PostgreSQL with Prisma Client Go
- **Auth**: JWT with bcrypt password hashing
- **Cache**: Redis for session storage
- **Validation**: Go Playground Validator
- **Environment**: Viper for configuration

### Web Frontend (React)
- **Framework**: Next.js 15 with App Router
- **State Management**: Zustand for global state
- **Data Fetching**: TanStack Query (React Query)
- **UI Components**: Shadcn/ui + Radix UI
- **Styling**: Tailwind CSS
- **Forms**: React Hook Form + Zod validation
- **Auth**: NextAuth.js or custom JWT implementation

### Mobile Apps
- **Android**: Kotlin + Jetpack Compose + Ktor Client
- **iOS**: Swift + SwiftUI + URLSession
- **State**: MVVM pattern for both platforms
- **Storage**: Keychain (iOS) / Keystore (Android)

### Shared Packages
- **api-client**: TypeScript types and API clients
- **database**: Prisma schema and utilities
- **shared-utils**: Common utilities and helpers

## 🚢 Deployment

### Backend
```bash
# Build Docker image
docker build -t my-app-backend ./backend

# Run with Docker Compose
docker-compose -f docker-compose.prod.yml up -d
```

### Web Frontend
```bash
# Build for production
pnpm build

# Deploy to Vercel, Netlify, or your preferred platform
```

## 📚 API Documentation

API endpoints akan tersedia di `http://localhost:8080/docs` setelah server backend berjalan.

### Authentication Endpoints
- `POST /api/auth/register` - User registration
- `POST /api/auth/login` - User login
- `POST /api/auth/logout` - User logout
- `GET /api/auth/me` - Get current user

### Posts Endpoints
- `GET /api/posts` - Get all posts
- `POST /api/posts` - Create new post
- `GET /api/posts/:id` - Get post by ID
- `PUT /api/posts/:id` - Update post
- `DELETE /api/posts/:id` - Delete post

## 🔐 Environment Variables

Lihat `.env.example` untuk konfigurasi yang diperlukan.

## 🤝 Contributing

1. Fork the repository
2. Create feature branch (`git checkout -b feature/amazing-feature`)
3. Commit changes (`git commit -m 'Add amazing feature'`)
4. Push to branch (`git push origin feature/amazing-feature`)
5. Open Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
>>>>>>> 581b89b (init project)
