package main

import (
	"fmt"
	"library/service/libhttp"
	"library/service/repository/db"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {

	err := db.InitDB()

	if err != nil {
		log.Fatalf("error occurred %v", err)
		return
	}

	fmt.Println("Completed the creation of all tables")

	server := gin.Default()

	libhttp.RegisterRoutes(server)

	server.Run(":8080")
}
