package service

import (
	"github.com/Ankit-Choudhary16/Internship/pkg/database"
	"github.com/Ankit-Choudhary16/Internship/pkg/models"
	//"github.com/googleapis/enterprise-certificate-proxy/darwin"
)


func GetBooks()[]models.Book{
	return database.GetBooks()
}


func GetUsers()[]models.User{
	return database.GetUsers()
}

func AddBooks(newBook models.Book){
	database.AddBooks(newBook)
}

func AddUsers(newUser models.User){
	database.AddUsers(newUser)
}

func GetBooksById(id string)(*models.Book,error){
	b,e:=database.GetBooksById(id)
	return b,e
}


func GetUsersById(id int)(*models.User,error){
	b,e:=database.GetUsersById(id)
	return b,e
}


func CheckOut(b *models.Book,u *models.User){
	database.CheckOut(b,u)

}

func CheckIn(b* models.Book, u *models.User){
	database.CheckIn(b,u)
}


func DeleteUsers(userId int){
	database.DeleteUsers(userId)
}