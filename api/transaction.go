package api

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	db "github.com/pattabi/Wallet-Service/db/sqlc"
)

type depositRequest struct {
	WalletID int64  `json:"wallet_id" binding:"required"`
	Amount   int64  `json:"amount" binding:"required,gt=0"` // gt=0 ensures positive numbers
	Currency string `json:"currency" binding:"required"`
}

type transactionRequest struct {
	FromWalletID int64  `json:"from_wallet_id" binding:"required"`
	ToWalletID   int64  `json:"to_wallet_id" binding:"required"`
	Amount       int64  `json:"amount" binding:"required,gt=0"`
	Currency     string `json:"currency" binding:"required"`
}

func (server *Server) createDeposit(ctx *gin.Context) {
	var req depositRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	wallet, err := server.store.GetWallet(ctx, req.WalletID)
	if err != nil {
		if err == sql.ErrNoRows {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "wallet not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if wallet.Currency != req.Currency {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "currency mismatch: wallet is " + wallet.Currency + " but request is " + req.Currency,
		})
		return
	}

	result, err := server.store.TransactionTx(ctx, db.TransactionTxParams{

		//deposit no sendwer wallet id
		FromWalletID: sql.NullInt64{Valid: false},

		//money goes into the wallet
		ToWalletID: req.WalletID,
		Amount:     req.Amount,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, result)
}

func (server *Server) createTransaction(ctx *gin.Context) {
	var req transactionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 1. Validate FromWallet (The Sender)
	fromWallet, err := server.store.GetWallet(ctx, req.FromWalletID)
	if err != nil {
		if err == sql.ErrNoRows {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "from_wallet not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Rule 1: Currency Check
	if fromWallet.Currency != req.Currency {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "from_wallet currency mismatch",
		})
		return
	}

	// Rule 2: Balance Check (Business Logic!)
	if fromWallet.Balance < req.Amount {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "insufficient funds",
		})
		return
	}

	// 2. Validate ToWallet (The Receiver)
	toWallet, err := server.store.GetWallet(ctx, req.ToWalletID)
	if err != nil {
		if err == sql.ErrNoRows {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "to_wallet not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if toWallet.Currency != req.Currency {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "to_wallet currency mismatch",
		})
		return
	}

	// 3. Perform the Magic
	result, err := server.store.TransactionTx(ctx, db.TransactionTxParams{
		FromWalletID: sql.NullInt64{Int64: req.FromWalletID, Valid: true},
		ToWalletID:   req.ToWalletID,
		Amount:       req.Amount,
	})

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}
