# DataIngestify

**DataIngestify** is an automated system that collects, processes, and stores shopping data (e.g., PDF receipts, invoices, email attachments) in a structured database. Its goal is to provide a central platform that makes personal spending easy to analyze and later visualize through a UI.

---

## 🚀 Vision

DataIngestify aims to:

- Ingest data from various sources (emails, APIs, PDFs, photos)
- Automatically extract and structure content
- Provide a REST API for accessing the data
- Offer a modern web frontend for data analysis

---

## 🧩 Architecture Overview

### Visualization

```mermaid
graph TB
    subgraph "User Interfaces"
        TB[Telegram Bot]
        FE[Frontend Dashboard<br/>SvelteKit]
    end
    
    subgraph "Backend Services"
        API[Golang Backend<br/>Chi REST API]
        PARSER[Python PDF Parser<br/>pypdf]
    end
    
    subgraph "Data Sources"
        GMAIL[Gmail Client<br/>Receipt Emails]
    end
    
    subgraph "Storage"
        DB[(PostgreSQL Database)]
    end
    
    TB -->|/ingest command| API
    FE -->|HTTP Requests| API
    API -->|Fetch Emails| GMAIL
    GMAIL -->|PDF Attachments| API
    API -->|Send PDF| PARSER
    PARSER -->|JSON Data| API
    API -->|Store/Retrieve Data| DB
    FE -->|Query Data| DB
    
    style TB fill:#0088cc,stroke:#005580,color:#fff
    style GMAIL fill:#ea4335,stroke:#b71c1c,color:#fff
    style PARSER fill:#3776ab,stroke:#1e4c7a,color:#fff
    style API fill:#00add8,stroke:#007396,color:#fff
    style DB fill:#336791,stroke:#1a3a5c,color:#fff
    style FE fill:#ff3e00,stroke:#c72e00,color:#fff
```

### **1. Telegram Bot**

- Triggers the data ingestion process via commands
- Communicates with the Golang backend

### **2. Golang Backend (Framework: Chi)**

- Manages the ingestion workflow
- Crawls Gmail for new receipts
- Sends PDF files to the Python parsing engine
- Persists data in the database
- Provides a REST API

### **3. Python Parsing Engine**

- Extracts content from PDFs (pypdf)
- Returns structured JSON data to the Golang backend

### **4. Database (Postgres)**

- Stores transactions, line items, and metadata
- Serves as the foundation for future analytics and UI

### **5. Frontend (SvelteKit)**

- Visualizes spending, statistics, and categories
- Allows filtering and analysis of the data

---

## 📥 Supported Sources (Initial)

- Gmail accounts
- PDF receipts from supermarkets (e.g., Rewe)

More sources will be added later.

---

## 🔧 Technologies

- **Go (Golang)** + Chi → Backend & orchestration
- **Python** + pypdf → PDF extraction
- **PostgreSQL** → Database
- **Telegram Bot API** → Triggering
- **React/Svelte/Vue** → Future UI

---

## ▶️ Sample Workflow

1. User sends `/ingest` command to the Telegram Bot
2. Golang backend receives the command
3. Backend searches Gmail for new PDFs
4. PDF is sent to the Python parsing engine
5. Python extracts data and returns JSON
6. Backend saves the data in the database
7. Data can be queried via the REST API

---

## 📌 Goals for Version 1

- [ ] Telegram Bot with `/ingest` command
- [ ] Gmail reader for PDF attachments
- [x] Python PDF extractor
- [x] Data model + database integration
- [x] REST API for transactions
- [x] SvelteKit Frontend Dashboard

---

## 🚀 Quick Start with Docker

### Prerequisites

- Docker and Docker Compose installed
- At least 2GB of free RAM
- Ports 5173, 8080, 5000, and 5432 available

### Setup

1. **Clone the repository**

   ```bash
   git clone <repository-url>
   cd data_ingestify
   ```

2. **Create environment file**

   ```bash
   cp .env.example .env
   ```

   Edit `.env` and add your configuration:
   - `TELEGRAM_BOT_TOKEN` - Your Telegram bot token (optional for now)
   - Other settings can use defaults

3. **Start all services**

   ```bash
   make up
   ```

   This will start:
   - PostgreSQL database (port 5432)
   - Go backend API (port 8080)
   - Python PDF parser (port 5000)
   - SvelteKit frontend (port 5173)

4. **Access the application**
   - Frontend: http://localhost:5173
   - Backend API: http://localhost:8080
   - API Health: http://localhost:8080/health

### Other Commands

```bash
make down          # Stop all services
make logs          # View logs
make restart       # Restart services
make build         # Rebuild Docker images
make clean         # Clean up everything
```

---

## 🛠️ Development Setup (Without Docker)

### Backend (Go)

```bash
cd backend
go mod download
go run cmd/server/main.go
```

### Frontend (SvelteKit)

```bash
cd frontend
npm install
npm run dev
```

### Python PDF Parser

```bash
cd pdf-parser
pip install -r requirements.txt
python app.py
```

### Database

You'll need PostgreSQL running locally. Import the schema:

```bash
psql -U postgres -d dataingestify -f database/init.sql
```

---

## 📁 Project Structure

```
data_ingestify/
├── backend/                 # Go backend (Chi framework)
│   ├── cmd/server/         # Application entry point
│   ├── internal/
│   │   ├── domain/         # Domain models and repositories
│   │   ├── application/    # Business logic/services
│   │   ├── adapters/       # External adapters (DB, API, etc.)
│   │   └── config/         # Configuration
│   └── Dockerfile
├── frontend/               # SvelteKit frontend
│   ├── src/
│   │   ├── routes/        # SvelteKit routes/pages
│   │   └── lib/           # Components and utilities
│   └── Dockerfile
├── pdf-parser/            # Python PDF extraction service
│   ├── app.py
│   ├── requirements.txt
│   └── Dockerfile
├── database/              # Database schema and migrations
│   └── init.sql
├── docker-compose.yml     # Docker orchestration
├── .env.example          # Environment variables template
└── Makefile              # Build commands
```

---

## 🎨 Frontend Features

The frontend uses a **VSCode dark theme** design with:

- **Dashboard**: Overview of transactions and statistics
- **Transactions**: Full transaction list with pagination
- **Analytics**: Spending insights (coming soon)
- **Upload**: PDF receipt upload interface
- **Settings**: Configuration panel (coming soon)

---

## 🔌 API Endpoints

### Transactions

- `GET /api/transactions` - List all transactions
- `GET /api/transactions/:id` - Get single transaction
- `POST /api/transactions` - Create transaction
- `DELETE /api/transactions/:id` - Delete transaction

### Health

- `GET /health` - Service health check

### PDF Parser

- `POST /parse` - Parse PDF receipt (Python service on port 5000)

---

## 🗄️ Database Schema

Main tables:

- `transactions` - Receipt/invoice records
- `line_items` - Individual products
- `stores` - Store information
- `categories` - Product categories
- `telegram_users` - Telegram bot users
- `email_accounts` - Email integration settings

See `database/init.sql` for full schema.

---

## 🔮 Roadmap

### v1.0 (Current)

- [x] Basic infrastructure
- [x] PostgreSQL database
- [x] REST API
- [x] PDF parser
- [x] Frontend dashboard
- [ ] Telegram bot integration
- [ ] Gmail integration

### v1.1 (Planned)

- [ ] Multi-store support improvements
- [ ] Advanced analytics
- [ ] Export to CSV/Excel
- [ ] Receipt image OCR
- [ ] Mobile app

### v2.0 (Future)

- [ ] Machine learning for better extraction
- [ ] Budgeting features
- [ ] Multi-user support
- [ ] API for third-party integrations

---

## 🤝 Contributing

Contributions are welcome! Please feel free to submit issues and pull requests.

---

## 📄 License

This project is for personal use.
