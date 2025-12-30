package db

import (
	"context"
	"database/sql"
)

// TransactionTxParams represents the INPUT to the transaction.
// This is what the caller provides.
type TransactionTxParams struct {
	FromWalletID sql.NullInt64 // NULL = external source (deposit)
	ToWalletID   int64         // destination wallet
	Amount       int64         // amount to move
}

// TransactionTxResult is what the transaction returns.
// Think of it as a "receipt".
type TransactionTxResult struct {
	LedgerEntry Ledger
	FromWallet  Wallet
	ToWallet    Wallet
}

// TransactionTx performs a full money movement automatically

func (store *Store) TransactionTx(
	ctx context.Context,
	arg TransactionTxParams,
) (TransactionTxResult, error) {
	var result TransactionTxResult
	// execTx ensures
	// everything runs in one DB transaction

	err := store.execTx(ctx, func(q *Queries) error {
		var err error

		//create ledger entry first

		result.LedgerEntry, err = q.CreateLedgerEntry(ctx, CreateLedgerEntryParams{
			FromWalletID: arg.FromWalletID,
			ToWalletID:   arg.ToWalletID,
			Amount:       arg.Amount,
			Status:       "success",
		})
		if err != nil {
			return err
		}
		//handele sender(debit)
		//if from wallet id exists then money is leaving the wallet

		if arg.FromWalletID.Valid {
			result.FromWallet, err = q.AddWalletBalance(ctx, AddWalletBalanceParams{
				ID:     arg.FromWalletID.Int64,
				Amount: -arg.Amount,
			})
			if err != nil {
				return err
			}
		}
		//handle reciver
		result.ToWallet, err = q.AddWalletBalance(ctx, AddWalletBalanceParams{
			ID:     arg.ToWalletID,
			Amount: arg.Amount,
		})
		if err != nil {
			return err
		}
		return nil
	})
	return result, err
}
