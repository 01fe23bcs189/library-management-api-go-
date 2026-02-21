# 📚 LibTrack – Library Management System API

![Go](https://img.shields.io/badge/Go-1.22-blue)
![Framework](https://img.shields.io/badge/Framework-Gin-green)
![Status](https://img.shields.io/badge/Status-Active-success)
![License](https://img.shields.io/badge/License-MIT-yellow)


## 🚀 Overview

**LibTrack** is a RESTful API built using **Go** and **Gin Framework** for managing library operations.

It allows:
- 📖 Add books
- 👩‍🎓 Checkout books
- 🔄 Return books
- 💰 Automatic fine calculation for late returns

## 🛠 Tech Stack

- **Language:** Go
- **Framework:** Gin
- **Architecture:** REST API
- **Testing Tool:** Postman
- **Version Control:** Git & GitHub


## 📂 Project Structure

libtrack/
│── main.go
│── go.mod
│── go.sum
│── README.md


## 📌 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST   | /books        | Add new book |
| GET    | /books        | Get all books |
| POST   | /checkout     | Checkout a book |
| POST   | /return       | Return a book |

## ▶️ How to Run

bash
go run main.go


Server runs on:
```
http://localhost:8080
```


## 🎯 Features

- Clean REST architecture
- In-memory data storage
- Automatic fine calculation
- JSON request/response handling

## 👩‍💻 Author

**Aishwarya Talikoti**  
Computer Science Student  
KLE Technological University  


⭐ If you like this project, give it a star!
