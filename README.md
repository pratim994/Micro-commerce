# Scalable Microservice eCommerce API

A scalable backend eCommerce application built using **Go, MongoDB, Docker, and NGINX**, following a microservices architecture.

The project separates core eCommerce functionalities into independent services, making the application easier to develop, maintain, scale, and deploy.

An NGINX API Gateway acts as the single entry point for client requests and routes them to the appropriate microservice.

---

## Table of Contents

- [Project Overview](#project-overview)
- [Features](#features)
- [Technology Stack](#technology-stack)
- [System Architecture](#system-architecture)
- [Microservices](#microservices)
- [API Documentation](#api-documentation)
- [Project Structure](#project-structure)
- [Prerequisites](#prerequisites)
- [Getting Started](#getting-started)
- [Environment Configuration](#environment-configuration)
- [Running the Application](#running-the-application)
- [API Usage Examples](#api-usage-examples)
- [Testing with Keploy](#testing-with-keploy)
- [CI/CD Pipeline](#cicd-pipeline)
- [Future Improvements](#future-improvements)
- [Contributing](#contributing)
- [License](#license)

---

## Project Overview

The Scalable Microservice eCommerce API is designed to provide backend functionality for an eCommerce platform.

Instead of building the entire application as a single monolithic service, the project uses independent microservices for different business functionalities.

Each service handles a specific responsibility and communicates with its own MongoDB database.

The NGINX API Gateway receives incoming HTTP requests and forwards them to the appropriate service.

### Architecture Highlights

- **Microservices Architecture:** Independent services for users, products, payments, orders, carts, and notifications.
- **API Gateway:** NGINX handles incoming requests and routes them to the respective services.
- **Database:** MongoDB provides persistent storage for service-specific data.
- **Containerization:** Docker and Docker Compose simplify application setup and deployment.
- **API Testing:** Keploy supports API recording and test-case generation.
- **Payment Integration:** Stripe integration for payment-related functionality.
- **Notification Integration:** Twilio integration for notification functionality.

---

## Features

- User registration and login.
- User information retrieval.
- Product creation, retrieval, updating, and deletion.
- Shopping cart management.
- Order creation and retrieval.
- Payment processing functionality.
- Notification functionality.
- NGINX-based API Gateway.
- Independent MongoDB instances for services.
- Docker-based microservice deployment.
- API testing using Keploy.

---

## Technology Stack

| Technology | Purpose |
|---|---|
| Go (Golang) | Backend development |
| MongoDB | Database |
| Docker | Containerization |
| Docker Compose | Multi-container orchestration |
| NGINX | API Gateway and request routing |
| Keploy | API testing |
| Stripe | Payment integration |
| Twilio | Notification integration |
| GitHub | Version control and collaboration |

---

# System Architecture

## High-Level System Design

The application follows a microservices architecture in which each service is responsible for a specific business capability.

Clients communicate with the backend through the NGINX API Gateway.

The gateway forwards requests to the appropriate Go microservice, which interacts with its corresponding MongoDB database.

### Architecture Diagram

```mermaid
flowchart TB
    Client["Client / Frontend / API Consumer"]

    Gateway["NGINX API Gateway<br/>Port: 82"]

    subgraph Services["Go Microservices"]
        User["User Service<br/>Port: 8080"]
        Product["Product Service<br/>Port: 8081"]
        Payment["Payment Service<br/>Port: 8082"]
        Order["Order Service<br/>Port: 8083"]
        Notification["Notification Service<br/>Port: 8084"]
        Cart["Cart Service<br/>Port: 8085"]
    end

    subgraph Databases["MongoDB Databases"]
        UserDB[("MongoDB User")]
        ProductDB[("MongoDB Product")]
        PaymentDB[("MongoDB Payment")]
        OrderDB[("MongoDB Order")]
        CartDB[("MongoDB Cart")]
    end

    Stripe["Stripe"]
    Twilio["Twilio"]

    Client --> Gateway

    Gateway --> User
    Gateway --> Product
    Gateway --> Payment
    Gateway --> Order
    Gateway --> Notification
    Gateway --> Cart

    User --> UserDB
    Product --> ProductDB
    Payment --> PaymentDB
    Order --> OrderDB
    Cart --> CartDB

    Payment --> Stripe
    Notification --> Twilio
```

### Request Flow

1. A client sends an HTTP request to the API Gateway.
2. NGINX receives the request on port `82`.
3. NGINX identifies the requested API path.
4. The gateway forwards the request to the corresponding Go microservice.
5. The microservice processes the request.
6. The service interacts with its MongoDB database or an external integration when required.
7. The response is returned through NGINX to the client.

### Design Principles

**1. Separation of Responsibilities**

Each microservice handles a specific business domain.

**2. Independent Data Storage**

Services use separate MongoDB instances, reducing direct database coupling.

**3. Centralized API Entry Point**

NGINX provides a common entry point for API consumers.

**4. Containerized Deployment**

Docker Compose manages the application containers and their networking.

**5. Independent Scalability**

The microservices can be scaled independently based on their workload.

---

## Microservices

| Service | Port | Responsibility |
|---|---:|---|
| User Service | 8080 | Registration, login, and user retrieval |
| Product Service | 8081 | Product catalog management |
| Payment Service | 8082 | Payment operations |
| Order Service | 8083 | Order management |
| Notification Service | 8084 | Sending notifications |
| Cart Service | 8085 | Shopping cart management |
| NGINX Gateway | 82 | API routing |

### Database Mapping

| Microservice | MongoDB Container |
|---|---|
| User | mongo-user |
| Product | mongo-product |
| Payment | mongo-payment |
| Order | mongo-order |
| Cart | mongo-cart |

The Notification Service currently does not have a MongoDB connection configured in the Compose configuration.

---

# API Documentation

All APIs can be accessed through the NGINX API Gateway.

**Base URL:**

```text
http://localhost:82
```

## 1. User Service

Responsible for user registration, authentication, and retrieving user information.

| Method | Endpoint | Description |
|---|---|---|
| GET | `/api/v1/users/:id` | Retrieve user by ID |
| POST | `/api/v1/users/register` | Register a new user |
| POST | `/api/v1/users/login` | Authenticate a user |

## 2. Product Service

Responsible for managing the product catalog.

| Method | Endpoint | Description |
|---|---|---|
| GET | `/api/v1/products/` | Retrieve all products |
| GET | `/api/v1/products/:id` | Retrieve product by ID |
| POST | `/api/v1/products/` | Create a product |
| PUT | `/api/v1/products/update/:id` | Update a product |
| DELETE | `/api/v1/products/:id` | Delete a product |

## 3. Payment Service

Responsible for payment-related operations.

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/v1/payment/` | Create/process payment |
| GET | `/api/v1/payment/:id` | Retrieve payment by ID |

## 4. Order Service

Responsible for creating and retrieving customer orders.

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/v1/orders/` | Create an order |
| GET | `/api/v1/orders/:id` | Retrieve order by ID |
| GET | `/api/v1/orders/user/:userid` | Retrieve orders by user ID |

## 5. Cart Service

Responsible for shopping cart operations.

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/v1/cart/` | Create a cart |
| GET | `/api/v1/cart/:userId` | Retrieve user cart |
| PUT | `/api/v1/cart/:userId/items` | Add/update cart items |
| DELETE | `/api/v1/cart/:userId/items/:productId` | Remove a cart item |
| DELETE | `/api/v1/cart/:userId/clear` | Clear the cart |

## 6. Notification Service

Responsible for notification operations.

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/v1/notification` | Send a notification |

> Note: These endpoints reflect the routes currently registered in the Go services. Request body schemas and authentication requirements should be documented alongside the corresponding handlers.

---

# Project Structure

The project follows a service-oriented structure.

```text
Scalable-Ecommerce/
│
├── user-service/
│
├── product-service/
│
├── payment-service/
│
├── order-service/
│
├── notification-service/
│
├── cart-service/
│
├── nginx/
│   └── api_gateway.conf
│
├── docker-compose.yml
│
├── .env
│
└── README.md
```

Each microservice contains its own application code, Docker configuration, and service-specific logic.

---

# Prerequisites

Make sure the following tools are installed:

- Go
- Docker
- Docker Compose
- Git
- Keploy CLI (for API testing)

Verify the installations:

```bash
go version
docker --version
docker compose version
git --version
```

---

# Getting Started

## 1. Clone the Repository

```bash
git clone https://github.com/pratim994/Micro-commerce.git

cd Micro-commerce
```

Make sure you are in the project root directory containing `docker-compose.yml`.

## 2. Configure Environment Variables

Create the required environment configuration files.

The services need their respective MongoDB connection strings and external integration credentials.

See [Environment Configuration](#environment-configuration).

## 3. Build and Start All Services

From the project root, execute:

```bash
docker compose up -d --build
```

This builds the Go application images and starts the microservices, MongoDB containers, and NGINX Gateway.

## 4. Verify Running Containers

```bash
docker compose ps
```

## 5. View Logs

View logs for all services:

```bash
docker compose logs -f
```

View logs for an individual service:

```bash
docker compose logs -f goapp-product
```

## 6. Stop the Application

```bash
docker compose down
```

To remove the associated named volumes as well:

```bash
docker compose down -v
```

**Warning:** Removing volumes deletes persisted database data.

---

# Environment Configuration

Configure the environment variables required by each service.

Example:

```env
MONGO_URI=mongodb://mongo-user:27017/

STRIPE_SECRET_KEY=your_stripe_secret_key

TWILIO_ACCOUNT_SID=your_twilio_account_sid
TWILIO_AUTH_TOKEN=your_twilio_auth_token
TWILIO_PHONE_NUMBER=your_twilio_phone_number
```

Each service should receive its own appropriate configuration.

For example:

**User Service**

```env
MONGO_URI=mongodb://mongo-user:27017/
```

**Product Service**

```env
MONGO_URI=mongodb://mongo-product:27017/
```

**Order Service**

```env
MONGO_URI=mongodb://mongo-order:27017/
```

**Payment Service**

```env
MONGO_URI=mongodb://mongo-payment:27017/
```

**Cart Service**

```env
MONGO_URI=mongodb://mongo-cart:27017/
```

> Important:
> - Use Docker Compose service names for MongoDB connections when containers communicate over the Docker network.
> - Never commit real API keys, passwords, or secrets to GitHub.
> - Add `.env` files to `.gitignore`.
> - Replace example credentials with your actual configuration.

---

# API Usage Examples

The following examples use the NGINX Gateway.

## 1. Create a Product

```bash
curl -X POST http://localhost:82/api/v1/products/ \
-H "Content-Type: application/json" \
-d '{
  "name": "Laptop",
  "description": "Gaming Laptop",
  "price": 75000
}'
```

## 2. Retrieve All Products

```bash
curl http://localhost:82/api/v1/products/
```

## 3. Retrieve a Product by ID

```bash
curl http://localhost:82/api/v1/products/PRODUCT_ID
```

Replace `PRODUCT_ID` with a valid MongoDB ObjectID.

## 4. Update a Product

```bash
curl -X PUT http://localhost:82/api/v1/products/update/PRODUCT_ID \
-H "Content-Type: application/json" \
-d '{
  "name": "Updated Laptop",
  "description": "Updated gaming laptop",
  "price": 85000
}'
```

## 5. Delete a Product

```bash
curl -X DELETE http://localhost:82/api/v1/products/PRODUCT_ID
```

> The examples above demonstrate the documented routes. Check the individual service handlers for the exact request fields required by each operation.

---

# Testing with Keploy

This project uses Keploy for API testing.

Keploy can record API interactions and generate test cases that help validate application behavior.

## 1. Install Keploy

Follow the official installation instructions:

https://keploy.io/

## 2. Record API Test Cases

Start recording while running the application:

```bash
keploy record -c "docker compose up"
```

Send API requests while recording so Keploy can capture the interactions.

## 3. Run API Tests

```bash
keploy test -c "docker compose up"
```

Keploy CLI options and container configuration may vary by version. Check the installed CLI help and configure the appropriate container name or application command for your setup.

## Testing Checklist

- [ ] User registration
- [ ] User login
- [ ] Product creation
- [ ] Product retrieval
- [ ] Product update
- [ ] Product deletion
- [ ] Cart operations
- [ ] Order creation
- [ ] Order retrieval
- [ ] Payment operations
- [ ] Notification operations
- [ ] NGINX API Gateway routing

---

# CI/CD Pipeline

The project documentation describes a CI/CD workflow intended to automate application validation and deployment.

### Continuous Integration (CI)

The CI process can include:

1. Checking out the source code.
2. Setting up the Go environment.
3. Downloading dependencies.
4. Running Go tests.
5. Building Docker images.
6. Validating the application before merging changes.

### Continuous Deployment (CD)

The CD process can include:

1. Building updated Docker images.
2. Tagging images with the appropriate version.
3. Authenticating with Docker Hub.
4. Pushing images to Docker Hub.
5. Deploying updated services.

> Note: Ensure the corresponding GitHub Actions workflows or other CI/CD configuration files are present in the repository before describing these stages as fully automated.

---

# Future Improvements

Potential improvements to make the application more production-ready:

- Implement centralized authentication and authorization using JWT.
- Add structured logging across all microservices.
- Introduce distributed tracing.
- Add health checks and service monitoring.
- Implement retries and timeouts for inter-service communication.
- Add API documentation using Swagger/OpenAPI.
- Introduce message-based communication using RabbitMQ or Kafka.
- Add rate limiting at the NGINX Gateway.
- Implement automated integration and end-to-end testing.
- Add Kubernetes support for container orchestration.
- Improve payment and order consistency with appropriate transaction and failure-handling strategies.


---

## Author

**Pratim**

GitHub: https://github.com/pratim994

---

⭐ If you find this project useful, consider giving the repository a star!