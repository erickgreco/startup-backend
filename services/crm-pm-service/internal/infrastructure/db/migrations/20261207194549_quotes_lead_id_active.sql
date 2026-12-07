-- +goose Up
CREATE UNIQUE INDEX idx_quotes_lead_id_active ON quotes(lead_id)
    WHERE lead_id IS NOT NULL AND status IN ('draft', 'sent');

-- +goose Down
DROP INDEX IF EXISTS idx_quotes_lead_id_active;
