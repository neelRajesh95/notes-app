# 🧠 Notes App (Go + MongoDB + JWT + File Upload API)

A lightweight REST API built with **Golang** featuring authentication, CRUD for notes, and secure file uploads using MongoDB.

---

## 🚀 Features

- 🔑 User Register & Login (JWT-based)
- 📝 Create, Read, Update, Delete Notes
- 📦 File Upload & Serve (images/docs)
- 🧱 MongoDB Database Integration
- ⚙️ Environment Config via `.env`
- 🔁 Auto Reload using `air` (like nodemon)

---

## 🏗 Folder Structure

notes-app/
├─ cmd/
│ └─ server/main.go
├─ internal/
│ ├─ handlers/
│ │ ├─ auth.go
│ │ ├─ notes.go
│ │ └─ upload.go
│ └─ middleware/
│ └─ auth.go
├─ uploads/ # Uploaded files
├─ go.mod
├─ go.sum
├─ .env
└─ README.md



---

## ⚙️ Setup & Run

### 1️⃣ Clone this repo
```bash
git clone https://github.com/neelRajesh95/notes-app.git
cd notes-app

2️⃣ Install dependencies
go mod tidy

3️⃣ Configure .env
PORT=8080
MONGO_URI=mongodb://localhost:27017
DB_NAME=notesdb
JWT_SECRET=myverysecretkey

4️⃣ Run the app
go run cmd/server/main.go