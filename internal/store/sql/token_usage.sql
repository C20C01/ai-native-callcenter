-- SPDX-License-Identifier: Apache-2.0

-- name: SaveCallTokenUsage :exec
INSERT INTO call_token_usage (call_id, provider, input_tokens, output_tokens, total_tokens)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (call_id) DO UPDATE SET
    provider = EXCLUDED.provider,
    input_tokens = EXCLUDED.input_tokens,
    output_tokens = EXCLUDED.output_tokens,
    total_tokens = EXCLUDED.total_tokens;

-- name: GetCallTokenUsage :one
SELECT * FROM call_token_usage WHERE call_id = $1;
