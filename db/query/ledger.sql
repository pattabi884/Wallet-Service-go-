-- name: CreateLedgerEntry :one
INSERT INTO ledger (
  from_wallet_id,
  to_wallet_id,
  amount,
  status
) VALUES (
  $1, $2, $3, $4
) RETURNING id, from_wallet_id, to_wallet_id, amount, status, created_at;

-- name: GetLedgerEntry :one
SELECT * FROM ledger WHERE id = $1 LIMIT 1;