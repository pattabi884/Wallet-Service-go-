package api

import (
	"github.com/gin-gonic/gin"
	db "github.com/pattabi/Wallet-Service/db/sqlc"
)

type Server struct {
	store  *db.Store
	router *gin.Engine
}

func NewServer(store *db.Store) *Server {
	server := &Server{store: store}
	router := gin.Default()

	router.POST("/users", server.createUser)
	router.POST("/deposit", server.createDeposit)
	router.POST("/createTransaction", server.createTransaction)
	server.router = router
	return server
}

// Start runs the HTTP server on a specific address
func (server *Server) Start(address string) error {
	return server.router.Run(address)
}
