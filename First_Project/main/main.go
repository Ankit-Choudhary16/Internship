package main

import (
	//"fmt"
	//"errors"
	//"net/http"
	//"strconv"

	//"github.com/Ankit-Choudhary16/Internship/pkg/models"
	"github.com/Ankit-Choudhary16/Internship/pkg/controller"
	"github.com/gin-gonic/gin"
)

func main() {

	router := gin.Default()
	router.GET("/books", controller.GetBooks)
	router.POST("/books", controller.AddBooks)
	router.GET("/books/:id", controller.GetBooksById)
	router.PATCH("/checkout", controller.CheckOut) // curl "localhost/checkout?id = value" --request "PATCH"
	router.PATCH("/checkin", controller.CheckIn)

	router.GET("/users", controller.GetUsers)
	router.POST("/users", controller.AddUsers)
	router.GET("/users/:id", controller.GetUsersById)
	router.DELETE("/users/:userId", controller.DeleteUsers)
	router.Run("localhost:8080")

}
