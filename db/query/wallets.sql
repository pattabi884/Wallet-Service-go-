-- name: CreateWallet :one
INSERT INTO wallets (
    user_id,
    balance,
    currency
) VALUES (
    $1, $2, $3
) RETURNING id, user_id, balance, currency, created_at;

-- name: AddWalletBalance :one
UPDATE wallets
SET balance = balance + sqlc.arg(amount)
WHERE id = sqlc.arg(id)
RETURNING *;


-- name: GetWallet :one
SELECT * FROM wallets
WHERE id = $1 LIMIT 1;