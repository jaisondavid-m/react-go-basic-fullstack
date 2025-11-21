package handlers

import (
	"library/config"
	"library/models"

	"github.com/gin-gonic/gin"
)

func GetBooks(c * gin.Context){
	rows,err := config.DB.Query("SELECT id,title FROM books")
	if err!=nil{
		c.JSON(500,gin.H{"error":err.Error()})
		return
	}
	var books []models.Book
	for rows.Next(){
		var b models.Book
		rows.Scan(&b.ID,&b.Title)
		books = append(books, b)
	}
	c.JSON(200,books)
}

func AddBooks(c *gin.Context){
	var nb models.NewBook

	if err := c.BindJSON(&nb); err!= nil{
		c.JSON(400,gin.H{"error":"Invalid input"})
		return
	}


	_,err := config.DB.Exec("INSERT INTO books (title) VALUES (?)",nb.Title)

	if err != nil{
		c.JSON(500,gin.H{"error":err.Error()})
		return
	}
	c.JSON(200,gin.H{"message":"Book Added Successfully"})
}