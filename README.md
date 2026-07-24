# E-Commerce Microservices Platform 🚀

A robust, distributed e-commerce backend built with **Go (Golang)**, **Gin Framework**, **Docker**, and modern security & observability patterns (**Zero Trust, API Gateway, Grafana, Loki, Promtail**).

## 🏛️ Architecture Overview

The system is split into autonomous microservices, each managing its own data store and communicating internally via a secured private Docker network (`ecommerce-net`). Only the **API Gateway** is exposed publicly.

```text
               ┌────────────────────────────────────────────────────────┐
               │                     RED DOCKER INTERNA                 │
               │                                                        │
               │   ┌──────────────┐          ┌──────────────────────┐   │
               │   │  users-api   │◄─────────┤     orders-api       │   │
               │   │  (users.db)  │  HTTP    │   (orders.db)        │   │
               │   └──────────────┘          └──────────┬───────────┘   │
               │                                        │               │
┌──────────────┐                                         │ Async        │
│ Client /     │    HTTP                                 ▼              │
│ Frontend     ├───────────► ┌──────────────────────┐ ┌──────────────────────┐
└──────────────┘             │     API Gateway      │ │  notifications-api   │
 (Puerto 8000)               │ (RateLimit/JWT/Proxy)│ │  (Sin DB / Interno)  │
 (Único expuesto)            └──────────┬───────────┘ └──────────────────────┘
                                        │ HTTP
                                        ▼
                             ┌──────────────────────┐
                             │    inventory-api     │
                             │   (inventory.db)     │
                             └──────────────────────┘
                                        ▲
                                        │ Logs (Promtail Docker Socket)
                                 ┌──────┴──────┐
                                 │    Loki     │ ◄─── Grafana (Puerto 3000)
                                 └─────────────┘
```

## 📦 Services Included

1. **`api-gateway` (Port 8000):** Public entry point. Handles Rate Limiting, Security Headers, JWT Authentication, unified Swagger documentation, and reverse proxying with header sanitization.
2. **`orders-api`:** Core orchestration service for creating orders, communicating with users, and deducting inventory.
3. **`users-api`:** User profiles and authentication management.
4. **`inventory-api`:** Product catalog and stock tracking.
5. **`notifications-api`:** Asynchronous notification and alert dispatching service protected by internal shared secrets.
6. **`adminer` (Port 8080):** Database management UI configured with passwordless login to inspect SQLite databases (`orders.db`, `users.db`, `inventory.db`) directly in real-time.
6. **`Observability Stack`:** **Grafana** (Port 3000), **Loki**, and **Promtail** for centralized log aggregation.

## 🛡️ Security & Zero Trust Architecture

- **Defense in Depth:** Microservices are isolated in an internal bridge network (`ecommerce-net`).
- **Zero Trust Internal Routing:** Inter-service requests propagate cryptographically secured context headers (`X-Gateway-Secret`, `X-User-ID`, `X-User-Role`) to prevent IDOR and BOLA vulnerabilities.
- **Perimeter Control:** Rate limiting and security headers enforced at the API Gateway.

## 🚀 Getting Started with Docker

Make sure you have [Docker](https://www.docker.com/) and Docker Compose installed.

1. Clone the repository and navigate to the root directory.
2. Build and run all microservices and the observability stack:
   ```bash
   docker compose up --build
   ```
3. Access the **API Gateway Swagger UI** at: `http://localhost:8000/swagger/index.html`
4. Access **Adminer (Database GUI)** at: `http://localhost:8080`
5. Access **Grafana Dashboards** at: `http://localhost:3000` (Credentials: `admin` / `admin`)

## 📄 License

This project is open-source and available under the terms of the [MIT License](LICENSE).