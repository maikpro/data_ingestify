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

### **1. Telegram Bot**

- Triggers the data ingestion process via commands
- Communicates with the Golang backend

### **2. Golang Backend (Gin)**

- Manages the ingestion workflow
- Crawls Gmail for new receipts
- Sends PDF files to the Python parsing engine
- Persists data in the database
- Provides a REST API

### **3. Python Parsing Engine**

- Extracts content from PDFs (pypdf, pdfplumber, custom parser)
- Returns structured JSON data to the Golang backend

### **4. Database**

- Stores transactions, line items, and metadata
- Serves as the foundation for future analytics and UI

### **5. (Future) Frontend**

- Visualizes spending, statistics, and categories
- Allows filtering and analysis of the data

---

## 📥 Supported Sources (Initial)

- Gmail accounts
- PDF receipts from supermarkets (e.g., Rewe)

More sources will be added later.

---

## 🔧 Technologies

- **Go (Golang)** + Gin → Backend & orchestration
- **Python** + pypdf/PDFParser → PDF extraction
- **PostgreSQL** (recommended) → Database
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
- [ ] Python PDF extractor
- [ ] Data model + database integration
- [ ] REST API for transactions
