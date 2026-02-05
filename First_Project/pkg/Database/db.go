package database

import (
	"errors"
	"strconv"
	"github.com/Ankit-Choudhary16/Internship/pkg/models"
)

var books = []models.Book{
	{ID: "1", Title: "War and Peace", Author: "Leo Tolstoy", Quantity: 5},
	{ID: "2", Title: "The Great Gatsby", Author: "F. Scott Fitzgerald", Quantity: 10},
}

var users = []models.User{
	{ID: 1, Firstname: "Ankit", Lastname: "Choudhary", Rent: map[int]int{}},
	{ID: 2, Firstname: "Khushi", Lastname: "Agarwal", Rent: map[int]int{}},
}

func GetBooks() []models.Book {
	return books
}

func GetUsers() []models.User {
	return users
}

func AddBooks(newBook models.Book) {
	books = append(books, newBook)
}

func AddUsers(newUser models.User) {
	users = append(users, newUser)
}

func GetBooksById(id string) (*models.Book, error) { // book is a structure and error is a built in data type ( not in error pkg)

	for i, b := range books {
		if b.ID == id {
			return &books[i], nil
		}
	}

	return nil, errors.New("book not found")
}


func GetUsersById(id int) (*models.User, error) { 

	for i, u := range users {
		if u.ID == id {
			return &users[i], nil // sending address because it faster than making a copu and sending
		}
	}

	return nil, errors.New("User not found")
}


func CheckOut(b *models.Book, u *models.User){
	bID , _ :=strconv.Atoi(b.ID)
	u.Rent[bID]+=1
	b.Quantity -= 1
}

func CheckIn(b *models.Book, u *models.User){
	bID , _ :=strconv.Atoi(b.ID)
	u.Rent[bID]-=1
	b.Quantity += 1
}


func DeleteUsers(userId int){


	//userId,_ :=strconv.Atoi(c.Param("userId"))
	var temp = []models.User{}

	for _,value := range users{
		if(value.ID!= userId){
			temp = append(temp, value)

		}
	}
	users = temp 

}