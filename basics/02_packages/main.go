package main

import (
	"basics/calculator"

	"github.com/gin-gonic/gin"
)

func main() {

	// using the internal package
	calculator.Add(1, 2)
	calculator.Subtract(1, 2)

	// using the external package
	r := gin.Default()
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	r.Run() // listen and serve on 0.0.0.0:8080 (for windows "localhost:8080")
}
