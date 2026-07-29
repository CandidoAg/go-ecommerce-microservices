# E-Commerce Microservices Platform 🚀

A robust, distributed e-commerce backend built with **Go (Golang)**, **Gin Framework**, orchestrated locally with **Kubernetes (Minikube)**, and modern security & observability patterns (**Zero Trust, API Gateway**).

## 🏛️ Architecture Overview

The system is split into autonomous microservices, each managing its own data store and communicating internally within the isolated Kubernetes cluster network. Only the **API Gateway** is accessed via port forwarding.

```text
               ┌─────────────────────────────────────────────────────────────────────────────┐
               │                        KUBERNETES CLUSTER (MINIKUBE)                        │
               │                                                                             │
┌─────────────┐│                                                                             │
│  Internet   ││                                                                             │
│(Cloudflare) ││                                                                             │
└──────┬──────┘│                                                                             │
       │       │                                                                             │
       │       │  Quick Tunnel (Puerto 8000)                                                 │
       └───────┼───────────────────────────────────────┐                                     │
               │                                       ▼                                     │
               │                        ┌────────────────────────────┐                       │
               │                        │          gateway           │                       │
               │                        │   (RateLimit/JWT/Proxy)    │                       │
               │                        └┬────────────┬────────────┬─┘                       │
               │                         │            │            │                         │
               │             ┌───────────┘            │            └──────────┐              │
               │             ▼                        ▼                       ▼              │
               │      ┌──────────────┐  HTTP  ┌──────────────┐  HTTP   ┌──────────────┐      │
               │      │ users-service│◄───────┤orders-service│────────►│  inventory-  │      │
               │      │  (users.db)  │        │ (orders.db)  │         │   service    │      │
               │      └──────────────┘        │  HTTP        │         │(inventory.db)│      │
               │                              └──────┬───────┘         └──────────────┘      │
               │                                     │                                       │
               │                                     │ HTTP                                  │
               │                                     ▼                                       │
               │                            ┌─────────────────┐                              │
               │                            │  notifications- │                              │
               │                            │     service     │                              │
               │                            │ (Sin DB/Interno)│                              │
               │                            └─────────────────┘                              │
               └─────────────────────────────────────────────────────────────────────────────┘
```

## 📦 Services Included

1. **`api-gateway` (Port 8000):** Public entry point. Handles Rate Limiting, Security Headers, JWT Authentication, unified Swagger documentation, and reverse proxying with header sanitization.
2. **`orders-api`:** Core orchestration service for creating orders, communicating with users, and deducting inventory.
3. **`users-api`:** User profiles and authentication management.
4. **`inventory-api`:** Product catalog and stock tracking.
5. **`notifications-api`:** Asynchronous notification and alert dispatching service protected by internal shared secrets.
6. **`Adminer & Observability`:** Database management UI and Grafana/Loki/Promtail stack (can be exposed via `port-forward` if deployed in the cluster).

## 🚀 Intelligent Deployment Script (`deploy.ps1`)

To automate and optimize the local development workflow on **Minikube**, the project includes an intelligent PowerShell script (`deploy.ps1`) designed to solve typical code synchronization and caching challenges in containers.

### How does the smart script work?
1. **Timestamp-Based Change Detection (`.build-cache`):** Recursively inspects `.go` source files inside each microservice folder (`api-gateway`, `orders-api`, etc.). If a service has no modifications since the last deployment, **it skips compilation** to save valuable time.
2. **Isolated Build Without Cache (`--no-cache`):** When code changes are detected, it dynamically moves into the respective service directory to compile cleanly using its own dedicated `go.mod` and Dockerfile context.
3. **Deep Cache Purging in Minikube:** Prevents the common Kubernetes issue where images tagged as `:latest` stay stuck in Minikube's internal container storage. Before loading the fresh image, the script executes an internal command (`minikube ssh -- docker rmi -f`) to wipe out stale layers.
4. **Forced Hot Reload (Rollout / Patch):** Applies Kubernetes manifests and dynamically patches the deployment annotations (`restartedAt`) to force the cluster to terminate old pods and instantly spin up new ones with the updated code.

## 🛡️ Security & Zero Trust Architecture

- **Defense in Depth:** Microservices are isolated within the internal Kubernetes cluster namespaces and services.
- **Zero Trust Internal Routing:** Inter-service requests propagate cryptographically secured context headers (`X-Gateway-Secret`, `X-User-ID`, `X-User-Role`) to prevent IDOR and BOLA vulnerabilities.
- **Perimeter Control:** Rate limiting and security headers enforced at the API Gateway.

## 🕹️ Getting Started & Local Workflow (Minikube)

Make sure you have [Docker](https://www.docker.com/), [Minikube](https://minikube.sigs.k8s.io/), and [Kubectl](https://kubernetes.io/docs/tasks/tools/) installed.

### 1. Start Minikube
```bash
minikube start
```

### 2.Deploy or Update using the Intelligent Script
Every time you make code changes in your microservices, run the script in PowerShell:

```powershell
.\deploy.ps1
```

### 3. Expose and Access the API Gateway (`Port-Forward`)
Since Kubernetes isolates services internally within the cluster, you must open a tunnel from your host machine using `kubectl port-forward` to test the API via browser, Postman, or curl:

```powershell
kubectl port-forward svc/gateway 8000:8000
```

### 4. Public Exposure via Cloudflare Quick Tunnel (Instant)
If you want to expose your API Gateway securely to the public internet instantly without creating accounts, tokens, or configuring routing rules, you can use **Cloudflare Quick Tunnels**:

1. Download the standalone official binary or installer (e.g., [cloudflared-windows-amd64.msi](https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-windows-amd64.msi)).
2. While your `port-forward` is active on port 8000, run this command in your terminal:
   ```bash
   cloudflared tunnel --url http://localhost:8000
   ```

This will generate a secure public URL automatically (e.g., https://<random-name>.trycloudflare.com) that maps directly to your local Minikube gateway, adapting the Swagger endpoints and responses dynamically.

## 📄 License

This project is open-source and available under the terms of the [MIT License](LICENSE).