*# LibTrack – Library Book Management System API*



*## 📌 Overview*

*LibTrack is a REST API built using Go and Gin framework.*

*It allows librarians to manage books, students to checkout and return books, and automatically calculates fine for late returns.*



*## 🚀 Features*

*- View all books*

*- Add new books*

*- Checkout books*

*- Return books*

*- Automatic fine calculation (₹10 per day)*



*## 🛠 Tech Stack*

*- Go (Golang)*

*- Gin Web Framework*

*- REST Architecture*



*## ▶️ How to Run*



*1. go mod tidy*

*2. go run main.go*

*3. Server runs on http://localhost:8080*



*## 📬 API Endpoints*



*GET /books*  

*POST /books*  

*POST /checkout/:id*  

*POST /return/:id*  



*## 🔮 Future Improvements*

*- Database integration (PostgreSQL)*

*- Reservation queue*

*- User authentication*

*- Concurrent checkout handling*

