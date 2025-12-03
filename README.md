# League Engine

**League Engine** is a robust backend service designed to manage football leagues, teams, schedules, and standings. Built with performance and scalability in mind, it leverages the power of Go and the reliability of PostgreSQL to provide a seamless experience for league administrators and users.

## 🚀 Features

- **League Management**: Create and manage multiple leagues with ease.
- **Team Management**: Register teams to specific leagues.
- **Automated Scheduling**: Generate fair and balanced match schedules automatically.
- **Standings Calculation**: Real-time calculation of league standings based on match results.
- **RESTful API**: Clean and intuitive API endpoints for easy integration.
- **Swagger Documentation**: Interactive API documentation for developers.

## 🛠️ Tech Stack

- **Language**: [Go](https://go.dev/) (Golang) 1.23+
- **Framework**: [Gin Web Framework](https://github.com/gin-gonic/gin)
- **Database**: [PostgreSQL](https://www.postgresql.org/)
- **ORM/SQL Builder**: [sqlx](https://github.com/jmoiron/sqlx)
- **Documentation**: [Swagger](https://swagger.io/) (via `swaggo`)

## 📋 Prerequisites

Before you begin, ensure you have the following installed:

- [Go](https://go.dev/dl/) (version 1.23 or higher)
- [PostgreSQL](https://www.postgresql.org/download/)
- [Git](https://git-scm.com/downloads)

## ⚡ Getting Started

### 1. Clone the Repository

```bash
git clone https://github.com/yourusername/league-engine.git
cd league-engine
```

### 2. Configure Environment Variables

Copy the example environment file and configure your database credentials:

```bash
cp .env.example .env
```

Open `.env` and update the `DATABASE_URL` with your PostgreSQL connection string:

```env
DATABASE_URL="postgres://user:password@localhost:5432/league_db?sslmode=disable"
```

### 3. Database Setup

Ensure your PostgreSQL server is running and create the database:

```bash
createdb league_db
```

Run the migrations to set up the schema (assuming you have a migration tool or manually execute the SQL files in `migrations/`):

```bash
# Example using a migration tool or manually executing SQL
psql -d league_db -f migrations/001_initial_schema.up.sql
```

### 4. Run the Application

```bash
go run cmd/api/main.go
```

The server will start on `http://localhost:8080`.

## 📖 API Documentation

Once the server is running, you can access the interactive Swagger API documentation at:

```
http://localhost:8080/swagger/index.html
```

This UI allows you to explore endpoints, view request/response schemas, and test API calls directly from your browser.

## 🧪 Running Tests

To run the test suite:

```bash
go test ./...
```

## 🤝 Contributing

We welcome contributions! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for details on how to get started, our code of conduct, and the process for submitting pull requests.

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
