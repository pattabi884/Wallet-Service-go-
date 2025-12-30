package db

import "context"

// CreateUserTxParams contains the input parameters of the signup transaction
type CreateUserTxParams struct {
	Username string
	Password string
	Currency string
}

// CreateUserTxResult is the result of the signup transaction
type CreateUserTxResult struct {
	User   User
	Wallet Wallet
}

func (store *Store) CreateUserTx(ctx context.Context, arg CreateUserTxParams) (CreateUserTxResult, error) {
	var result CreateUserTxResult

	err := store.execTx(ctx, func(q *Queries) error {
		var err error

		// 1. Create the User
		result.User, err = q.CreateUser(ctx, CreateUserParams{
			Username:     arg.Username,
			PasswordHash: arg.Password, // In real life, hash this before sending!
		})
		if err != nil {
			return err
		}

		// 2. Create the Wallet
		// CRITICAL: We use result.User.ID (from step 1) to link the wallet
		result.Wallet, err = q.CreateWallet(ctx, CreateWalletParams{
			UserID:   result.User.ID,
			Balance:  0,
			Currency: arg.Currency,
		})
		if err != nil {
			return err
		}

		return nil
	})

	return result, err
}