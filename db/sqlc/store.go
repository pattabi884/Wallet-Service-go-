package db 
import (
	"context"
	"database/sql"
	"fmt"
)

type Store struct{
	*Queries //embedding
	db   *sql.DB
}

func NewStore(db *sql.DB) *Store{
	return &Store{
		db:   db,
		Queries: New(db),
	}
}

func (store *Store) execTx(ctx context.Context, fn func(*Queries) error) error{
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	// safey roolback if panic happens
	defer func(){
		if p := recover(); p != nil{
			_ = tx.Rollback()
			panic(p)
		}
	}()




	// create a new Queries object that uses this transaction

	q := New(tx)
	// Run the function (fn) that contains our buinsess logic
	err = fn(q)

	if err != nil{
		if rbErr := tx.Rollback(); rbErr != nil{
			return fmt.Errorf("tx err: %v, rb err: %v", err, rbErr)
		}
		return err
	}
	//Success case commit
	return tx.Commit()


}