-- SPDX-License-Identifier: Apache-2.0

-- +goose Up
-- The AI leg can finish before a transferred call has a CDR.
CREATE TABLE call_token_usage (
    call_id uuid PRIMARY KEY,
    provider text NOT NULL,
    input_tokens bigint NOT NULL CHECK (input_tokens >= 0),
    output_tokens bigint NOT NULL CHECK (output_tokens >= 0),
    total_tokens bigint NOT NULL CHECK (total_tokens >= 0)
);

-- +goose Down
DROP TABLE call_token_usage;
