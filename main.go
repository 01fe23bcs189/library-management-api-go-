package main

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type Book struct {
	ID         int       `json:"id"`
	Title      string    `json:"title"`
	Author     string    `json:"author"`
	Available  bool      `json:"available"`
	BorrowedAt time.Time `json:"borrowed_at"`
}

var books = []Book{
	{ID: 1, Title: "Go Basics", Author: "John Doe", Available: true},
}

func main() {
	r := gin.Default()

	r.GET("/books", getBooks)
	r.POST("/books", addBook)
	r.POST("/checkout/:id", checkoutBook)
	r.POST("/return/:id", returnBook)

	r.Run(":8080")
}

func getBooks(c *gin.Context) {
	c.JSON(http.StatusOK, books)
}

func addBook(c *gin.Context) {
	var newBook Book
	if err := c.BindJSON(&newBook); err != nil {
		return
	}
	newBook.Available = true
	books = append(books, newBook)
	c.JSON(http.StatusCreated, newBook)
}

func checkoutBook(c *gin.Context) {
	idParam := c.Param("id")
	id, _ := strconv.Atoi(idParam)

	for i, b := range books {
		if b.ID == id {
			if !b.Available {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Book not available"})
				return
			}
			books[i].Available = false
			books[i].BorrowedAt = time.Now()
			c.JSON(http.StatusOK, gin.H{"message": "Book checked out"})
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
}

func returnBook(c *gin.Context) {
	idParam := c.Param("id")
	id, _ := strconv.Atoi(idParam)

	for i, b := range books {
		if b.ID == id {
			books[i].Available = true

			days := int(time.Since(b.BorrowedAt).Hours() / 24)
			fine := days * 10

			c.JSON(http.StatusOK, gin.H{
				"message": "Book returned",
				"fine":    fine,
			})
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
}