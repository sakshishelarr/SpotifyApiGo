package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type album struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

var albums = []album{
	{ID: "1", Name: "Sunflower", Artist: "Post Malone", Price: 45.67},
	{ID: "2", Name: "Yellow", Artist: "Coldplay", Price: 55.67},
	{ID: "3", Name: "Apocalypse", Artist: "CAS", Price: 57.21},
	{ID: "4", Name: "Slim Shady", Artist: "Eminem", Price: 45.67},
}

// get function
func getAlbums(c *gin.Context){
	c.IndentedJSON(http.StatusOK,albums)
}

// get specific id
func getAlbumById(c *gin.Context){
	id := c.Param("id")

	for _,val := range albums{
		if val.ID == id{
			c.IndentedJSON(http.StatusOK,val)
		}
	}
	c.IndentedJSON(http.StatusNotFound,gin.H{"message":"album not found"})
}
//post function
func postAlbum(c *gin.Context){
	var newAlbum album

	err := c.BindJSON(&newAlbum)
	if err!=nil{
		return
	}

	albums = append(albums, newAlbum)

	c.IndentedJSON(http.StatusCreated,albums)
}

//delete function

func main(){
	router := gin.New()

	router.GET("/albums",getAlbums)
	router.POST("/albums",postAlbum)
	router.GET("/albums/:id",getAlbumById)

	router.Run("localhost:8080")
}