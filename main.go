package main

import (
	"net/http" //provides constants like http.StatusOK (200 OK).

	"github.com/gin-gonic/gin" //the Gin framework library.
)

// album represents data about a record album.
// `json:"id"` are struct tags: tell Go how to convert between Go fields and JSON keys.
// This ensures when you send data over HTTP, it’s in JSON format clients expect.
// e.g., ID field → "id" in JSON.
type album struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

// albums slice to seed record album data.
var albums = []album{
	{ID: "1", Title: "Blue Train", Artist: "John Coltrane", Price: 56.99},
	{ID: "2", Title: "Jeru", Artist: "Gerry Mulligan", Price: 17.99},
	{ID: "3", Title: "Sarah Vaughan and Clifford Brown", Artist: "Sarah Vaughan", Price: 39.99},
}

// This is the Main function, router setup
func main() {
	//The router is the part of Gin that decides which handler function should run when a request comes in.
	//:= is Go’s short variable declaration operator, regular version: var router = gin.Default()
	// creates a new Gin router with logging & recovery middleware
	// - Logger (prints requests to console)
	// - Recovery (prevents crashes from panics)
	router := gin.Default()

	//tells the router: “If someone does a GET request to /albums, call getAlbums.”
	router.GET("/albums", getAlbums)
	router.GET("/albums/:id", getAlbumByID)
	router.POST("/albums", postAlbums)
	//starts an HTTP server on http://localhost:8080.
	router.Run("0.0.0.0:8080")
	//router.Run("localhost:8080")
}

// getAlbums responds with the list of all albums as JSON. This is a Handler Function
func getAlbums(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, albums)
}

//A handler is a function that runs when someone makes a request to your API.
// Parameters: c *gin.Context → contains everything about the request & response.
// c.IndentedJSON(http.StatusOK, albums):
// Sets HTTP status → 200 OK.
// Converts the albums slice → JSON format.
// Sends JSON back to client.
// IndentedJSON just makes the JSON pretty-printed (for debugging). You could use c.JSON for compact output.

// postAlbums adds an album from JSON received in the request body. This is also a handler function
func postAlbums(c *gin.Context) {
	var newAlbum album //declares an empty album struct newAlbum

	// Call BindJSON to bind the received JSON to newAlbum.
	//Run c.BindJSON(&newAlbum) and assign the result to err, if successfully, err is nil
	if err := c.BindJSON(&newAlbum); err != nil {
		return
	}

	// Add the new album to the slice.
	albums = append(albums, newAlbum)
	c.IndentedJSON(http.StatusCreated, newAlbum) // response with status code 201 created, and the Json of the new album
}

// getAlbumByID locates the album whose ID value matches the id
// parameter sent by the client, then returns that album as a response.
func getAlbumByID(c *gin.Context) {
	id := c.Param("id") //use c.Param to retrieve the id path parameter from the URL

	// Loop over the list of albums, looking for an album whose ID value matches the parameter.
	for _, a := range albums {
		if a.ID == id {
			c.IndentedJSON(http.StatusOK, a)
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
}
