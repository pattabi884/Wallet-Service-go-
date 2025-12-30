package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	db "github.com/pattabi/Wallet-Service/db/sqlc"
)

// createUser handles POST /users
func (server *Server) createUser(ctx *gin.Context) {
	// Step 1: Define a struct that matches the expected JSON body
	// This is NOT the DB struct — this is the API input contract by keeping this inside the function we are preventing api concerns form leaking into your database models
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Currency string `json:"currency"`
	}

	// Step 2: Read and validate JSON body
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	// Step 3: (Pretend) hash the password
	// In real code you'd use bcrypt here
	hashedPassword := "hashed_" + req.Password

	// Step 4: Call the transaction layer
	result, err := server.store.CreateUserTx(ctx, db.CreateUserTxParams{
		Username: req.Username,
		Password: hashedPassword,
		Currency: req.Currency,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Step 5: Send response back to client
	ctx.JSON(http.StatusOK, gin.H{
		"user":   result.User,
		"wallet": result.Wallet,
	})
}
