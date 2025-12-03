# Go MVC Architecture

A robust Go application implementing the MVC (Model-View-Controller) architecture, built with [Fiber](https://gofiber.io/), [MongoDB](https://www.mongodb.com/), and [Redis](https://redis.io/).

## 🚀 Features

-   **MVC Architecture**: Clean separation of concerns.
-   **Fiber Framework**: Fast and low-memory footprint web framework.
-   **Database**: MongoDB for data storage.
-   **Caching**: Redis for high-performance caching.
-   **CLI Support**: Built with [Cobra](https://github.com/spf13/cobra) for command-line interactions.
-   **Docker Ready**: Includes Dockerfile and Docker Compose setup.

## 📋 Prerequisites

Before you begin, ensure you have the following installed:

-   [Go](https://go.dev/dl/) (version 1.24 or higher)
-   [Docker](https://www.docker.com/products/docker-desktop) & Docker Compose (recommended for running dependencies)

## 🛠️ Installation

1.  **Clone the repository**
    ```bash
    git clone <repository-url>
    cd <repository-name>
    ```

2.  **Setup Environment Variables**
    Copy the example environment file and configure it as needed.
    ```bash
    cp .env.example .env
    ```
    Update `.env` with your configuration (database credentials, ports, etc.).

3.  **Install Dependencies**
    ```bash
    go mod download
    ```

## 🏃‍♂️ Running the Application

### Method 1: Local Development (Recommended)

1.  **Start Dependencies (MongoDB & Redis)**
    You can use Docker Compose to start just the database services:
    ```bash
    docker-compose up -d mongo redis
    ```

2.  **Run the Application**
    ```bash
    go run cli/main.go start
    ```
    The server will start at `http://127.0.0.1:5000` (or the port defined in your `.env`).

### Method 2: Full Docker Setup

Run the entire application stack (App + Mongo + Redis) using Docker Compose:

```bash
docker-compose up -d
```
The application will be accessible at `http://localhost:5001`.

## 🔌 API Endpoints

The application exposes the following RESTful endpoints under `/api/v1`:

### Auth
-   `POST /api/v1/auth/` - Authentication endpoint
-   `GET  /api/v1/auth/` - Get user params (Requires Auth Token)

### Users
-   `POST /api/v1/users/` - Create a new user
-   `GET  /api/v1/users/` - Get all users
-   `GET  /api/v1/users/:id` - Get user by ID

## 📂 Project Structure

```
.
├── cli/            # Command-line interface entry points
│   ├── commands/   # Cobra commands (start, root, etc.)
│   └── main.go     # CLI entry point
├── pkg/            # Shared packages and utilities
├── src/            # Application source code
│   ├── configs/    # Configuration logic
│   ├── controllers/# Request handlers
│   ├── models/     # Data models
│   ├── repository/ # Database access layer
│   └── routes/     # Route definitions
├── .env.example    # Environment variables example
├── docker-compose.yml # Docker services configuration
└── go.mod          # Go module definition
```
