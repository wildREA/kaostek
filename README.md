# Astro Starter Kit: Basics

```sh
npm create astro@latest -- --template basics
```

> 🧑‍🚀 **Seasoned astronaut?** Delete this file. Have fun!

## Project Structure

Inside of your Astro project, you'll see the following folders and files:

```text
/
├── public/
│   └── favicon.svg
├── src
│   ├── assets
│   │   └── astro.svg
│   ├── components
│   │   └── Welcome.astro
│   ├── layouts
│   │   └── Layout.astro
│   └── pages
│       └── index.astro
└── package.json
```

## Data flow

The data is queried by selection from a view and scanned into the Product struct, where it then gets parsed through its respective handler and gets mapped by Astro.

```text
DB rows
  ↓
domain.Product
  ↓
JSON array (/products)
  ↓ fetch()
  ↓
Astro map() (SSR phase)
  ↓
<table><tr>
```

To learn more about the folder structure of an Astro project, refer to [our guide on project structure](https://docs.astro.build/en/basics/project-structure/).

## Commands

All commands are run from the root of the project, from a terminal:

| Command                   | Action                                           |
| :------------------------ | :----------------------------------------------- |
| `npm install`             | Installs dependencies                            |
| `npm run dev`             | Starts local dev server at `localhost:4321`      |
| `npm run build`           | Build your production site to `./dist/`          |
| `npm run preview`         | Preview your build locally, before deploying     |
| `npm run astro ...`       | Run CLI commands like `astro add`, `astro check` |
| `npm run astro -- --help` | Get help using the Astro CLI                     |

## Tech Stack

### Frontend
- **[Astro](https://astro.build/)** (v5.16.9) - Modern web framework with server-side rendering (SSR)
- **TypeScript** - Type-safe JavaScript for better development experience
- **CSS** - Custom styling for components

### Backend
- **[Go](https://go.dev/)** (v1.25.5) - High-performance API server
- **[go-sql-driver/mysql](https://github.com/go-sql-driver/mysql)** - MySQL database driver
- **[godotenv](https://github.com/joho/godotenv)** - Environment variable management

### Database
- **MySQL** - Relational database for product data storage

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────┐
│                         CLIENT BROWSER                              │
│                    (http://localhost:4321)                          │
└────────────────────────────────┬────────────────────────────────────┘
                                 │
                                 │ HTTP Request
                                 ▼
┌─────────────────────────────────────────────────────────────────────┐
│                      ASTRO SSR SERVER                               │
│  ┌──────────────────────────────────────────────────────────────┐  │
│  │  Pages Layer (src/pages/)                                    │  │
│  │    • index.astro  ──►  Renders main page                     │  │
│  └────────────────────┬─────────────────────────────────────────┘  │
│                       │                                             │
│  ┌────────────────────▼─────────────────────────────────────────┐  │
│  │  Components Layer (src/components/)                          │  │
│  │    • Products.astro  ──►  Product display component          │  │
│  │    • Layout.astro    ──►  Page layout wrapper                │  │
│  └────────────────────┬─────────────────────────────────────────┘  │
│                       │                                             │
│  ┌────────────────────▼─────────────────────────────────────────┐  │
│  │  API Client Layer (src/lib/)                                 │  │
│  │    • api.ts  ──►  fetch("http://localhost:8080/products")    │  │
│  └────────────────────┬─────────────────────────────────────────┘  │
└────────────────────────┼─────────────────────────────────────────────┘
                         │
                         │ HTTP GET /products
                         │
                         ▼
┌─────────────────────────────────────────────────────────────────────┐
│                   GO API SERVER (:8080)                             │
│  ┌──────────────────────────────────────────────────────────────┐    │
│  │  main.go                                                      │   │
│  │    • Initialize DB connection                                │    │
│  │    • Register routes & middleware                            │    │
│  │    • Start HTTP server                                       │    │
│  └────────────────────┬─────────────────────────────────────────┘    │
│                       │                                              │
│  ┌────────────────────▼─────────────────────────────────────────┐    │
│  │  Middleware Layer (middleware/)                              │    │
│  │    • cors.go    ──►  Handle cross-origin requests            │    │
│  │    • errors.go  ──►  Error handling & recovery               │    │
│  └────────────────────┬─────────────────────────────────────────┘    │
│                       │                                              │
│  ┌────────────────────▼─────────────────────────────────────────┐    │
│  │  Handlers Layer (handlers/)                                  │    │
│  │    • products.go  ──►  GetProducts() endpoint logic          │    │
│  └────────────────────┬─────────────────────────────────────────┘    │
│                       │                                              │
│  ┌────────────────────▼─────────────────────────────────────────┐    │
│  │  Domain Layer (domain/)                                      │    │
│  │    • product.go  ──►  Product struct definition              │    │
│  └────────────────────┬─────────────────────────────────────────┘    │
│                       │                                              │
│  ┌────────────────────▼─────────────────────────────────────────┐    │
│  │  Database Layer (db/)                                        │    │
│  │    • connection.go  ──►  MySQL connection pool               │    │
│  └────────────────────┬─────────────────────────────────────────┘    │
└───────────────────────┼─────────────────────────────────────────────┘
                        │
                        │ SQL Query
                        ▼
┌─────────────────────────────────────────────────────────────────────┐
│                      MYSQL DATABASE                                 │
│    • Products table                                                 │
│    • Stores product data (id, name, price)                    │
└─────────────────────────────────────────────────────────────────────┘
```

## Component Breakdown

### Frontend (Astro)

#### **src/pages/index.astro**
Entry point of the application. Server-renders the page at build time or on request, calling the Products component to display data.

#### **src/components/Products.astro**
Fetches and displays product data during SSR. Uses the API client to retrieve products from the Go backend and renders them in an HTML table.

#### **src/components/Layout.astro**
Common layout wrapper providing consistent HTML structure, head metadata, and global styles across all pages.

#### **src/lib/api.ts**
TypeScript API client utilities. Contains helper functions like `getProducts()` to make HTTP requests to the Go backend.

#### **src/styles/**
Custom CSS files for styling components and global layout.

### Backend (Go)

#### **data-access/main.go**
Application entry point. Initializes database connection, registers HTTP routes with middleware, and starts the server on port 8080.

#### **data-access/handlers/products.go**
HTTP request handlers. `GetProducts()` queries the database, marshals results to JSON, and sends response to clients.

#### **data-access/middleware/cors.go**
CORS middleware enabling cross-origin requests from the Astro frontend (localhost:4321 → localhost:8080).

#### **data-access/middleware/errors.go**
Error handling middleware for catching panics and providing graceful error responses.

#### **data-access/domain/product.go**
Domain models and business logic. Defines the `Product` struct with JSON/database field mappings.

#### **data-access/db/connection.go**
Database connection management. Establishes MySQL connection pool using environment variables for credentials.

## Request Flow

1. **User visits page** → Browser requests `http://localhost:4321`
2. **Astro SSR** → Server executes `index.astro` and `Products.astro`
3. **API call** → `api.ts` fetches `http://localhost:8080/products`
4. **Go backend** → Receives request, applies CORS middleware
5. **Handler** → `GetProducts()` processes request
6. **Database query** → MySQL returns product rows
7. **Serialization** → Products marshaled to JSON
8. **Response** → JSON sent back to Astro
9. **Rendering** → Astro maps products to HTML table
10. **Delivery** → Fully rendered HTML sent to browser

## Getting Started

### Prerequisites
- Node.js (for Astro frontend)
- Go 1.25.5+ (for backend API)
- MySQL database

### Setup

1. **Install frontend dependencies:**
   ```sh
   npm install
   ```

2. **Configure backend environment:**
   Create `.env` file in `/data-access/` with your MySQL credentials:
   ```env
   DB_USER=your_username
   DB_PASSWORD=your_password
   DB_HOST=localhost
   DB_PORT=3306
   DB_NAME=your_database
   ```

3. **Start the Go API server:**
   ```sh
   cd data-access
   go run main.go
   ```
   Server runs on `http://localhost:8080`

4. **Start the Astro dev server:**
   ```sh
   npm run dev
   ```
   Frontend runs on `http://localhost:4321`

## Developer Notes

- The Go backend must be running before starting Astro, as SSR requires API access
- CORS is configured to allow requests from `localhost:4321`
- Product data is fetched during server-side rendering for optimal performance
- Database queries use connection pooling for efficient resource management
