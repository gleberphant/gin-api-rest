package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/gleberphant/gin-api-rest/database"
	"github.com/gleberphant/gin-api-rest/routes"
)

// run server
func main() {

	fmt.Println("GIN -API - REST")

	//conexao banco de dados
	database.ConectaComBancoDados()

	// server up
	r := gin.Default()

	routes.HandleRequests(r)

	if err := r.Run(); err != nil {
		log.Fatalf("Server Error %v", err)
	}

}
