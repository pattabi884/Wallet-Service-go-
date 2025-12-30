CREATE TABLE ledger (
  id BIGINT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
  from_wallet_id BIGINT, -- NULL for Deposits
  to_wallet_id BIGINT NOT NULL, -- The user receiving the money
  amount BIGINT NOT NULL, -- Positive value in cents
  status VARCHAR(20) NOT NULL DEFAULT 'pending',
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Foreign Keys
ALTER TABLE ledger ADD FOREIGN KEY (from_wallet_id) REFERENCES wallets (id);
ALTER TABLE ledger ADD FOREIGN KEY (to_wallet_id) REFERENCES wallets (id);

-- Indexes for performance
CREATE INDEX ON ledger (from_wallet_id);
CREATE INDEX ON ledger (to_wallet_id);
CREATE INDEX ON ledger (from_wallet_id, to_wallet_id);