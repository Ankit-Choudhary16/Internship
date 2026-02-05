package controller

import (
	"net/http"
	"strconv"

	"github.com/Ankit-Choudhary16/Internship/pkg/models"
	"github.com/Ankit-Choudhary16/Internship/pkg/service"
	"github.com/gin-gonic/gin"
)

func GetBooks(c *gin.Context) {
	c.IndentedJSON(200, service.GetBooks())
}

func GetUsers(c *gin.Context) {
	c.IndentedJSON(200, service.GetUsers())

}

func AddBooks(c *gin.Context) {
	var newBook models.Book
	// Just validate the json and call controller func
	if err := c.BindJSON(&newBook); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	service.AddBooks(newBook)
	//books = append(books, newBook)

	c.IndentedJSON(http.StatusCreated, newBook)

	// either of these would work
	//c.IndentedJSON(201 , gin.H{"id": newBook.ID, "title": newBook.Title, "author": newBook.Author, "quantity": newBook.Quantity})
}

func AddUsers(c *gin.Context) {
	var newUser models.User

	err := c.BindJSON(&newUser)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Check your Input"})
		return
	}
	service.AddUsers(newUser)
	c.IndentedJSON(http.StatusOK, newUser)

}

func GetBooksById(c *gin.Context) {
	id := c.Param("id") // id would be of type string
	b, e := service.GetBooksById(id)

	if e != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Book not found"})

	}

	c.IndentedJSON(http.StatusOK, b)

}

func GetUsersById(c *gin.Context) {
	id1 := c.Param("id")
	id, _ := strconv.Atoi(id1)

	u, e := service.GetUsersById(id)

	if e != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Book not found"})

	}

	c.IndentedJSON(http.StatusOK, u)

}

func CheckOut(c *gin.Context) {
	id, ok := c.GetQuery("bookid")
	b2, ok2 := c.GetQuery("userid")

	userId, _ := strconv.Atoi(b2)
	if ok == false {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "book id parameter not found"})
		return
	}
	if ok2 == false {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "user id parameter not found"})
		return
	}
	//check if book exist
	b, e := service.GetBooksById(id)
	if e != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Book not found"})
		return
	}
	//check if user exist
	u, e2 := service.GetUsersById(userId)
	if e2 != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "User not found"})
		return
	}
	//bID , _ :=strconv.Atoi(id) //since b.ID was in string and the map u.rent has key values as integer
	if b.Quantity == 0 {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "book out of stock"})
		return
	}
	service.CheckOut(b, u)

	c.IndentedJSON(http.StatusOK, gin.H{"book": b, "user": u})
}

func CheckIn(c *gin.Context) {
	id, ok := c.GetQuery("bookid")
	b2, ok2 := c.GetQuery("userid")

	userId, _ := strconv.Atoi(b2) //converts string to int
	if ok == false {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "book id parameter not found"})
		return
	}
	if ok2 == false {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "user id parameter not found"})
		return
	}
	//check if book exist
	b, e := service.GetBooksById(id)
	if e != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Book not found"})
		return
	}
	//check fi user exist
	u, e2 := service.GetUsersById(userId)
	if e2 != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "User not found"})
		return
	}
	bID, _ := strconv.Atoi(id) //since b.ID was in string and the map u.rent has key values as integer
	if u.Rent[bID] == 0 {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "User has not rented this book"})
		return
	}

	service.CheckIn(b, u)
	c.IndentedJSON(http.StatusOK, gin.H{"book": b, "user": u})
}

func DeleteUsers(c *gin.Context) {

	userId, _ := strconv.Atoi(c.Param("userId"))
	service.DeleteUsers(userId)

}
