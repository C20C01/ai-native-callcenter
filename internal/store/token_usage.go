// SPDX-License-Identifier: Apache-2.0

package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rasonyang/ai-native-callcenter/internal/store/queries"
)

// SaveCallTokenUsage stores the provider's final reported snapshot for the AI leg.
func (l *LedgerStore) SaveCallTokenUsage(ctx context.Context, callID uuid.UUID, provider string, input, output, total int64) error {
	return l.q.SaveCallTokenUsage(ctx, queries.SaveCallTokenUsageParams{
		CallID: callID, Provider: provider, InputTokens: input, OutputTokens: output, TotalTokens: total,
	})
}

// GetCDRDetail adds usage only to the detail read. It can outlive a CDR
// rewrite, and is independent of which leg originally wrote the CDR.
func (l *LedgerStore) GetCDRDetail(ctx context.Context, callID uuid.UUID) (CDR, error) {
	cdr, err := l.GetCDR(ctx, callID)
	if err != nil {
		return CDR{}, err
	}
	usage, err := l.q.GetCallTokenUsage(ctx, callID)
	if errors.Is(err, pgx.ErrNoRows) {
		return cdr, nil
	}
	if err != nil {
		return CDR{}, fmt.Errorf("get call token usage: %w", err)
	}
	if cdr.Tech == nil {
		cdr.Tech = make(map[string]any)
	}
	cdr.Tech["aiTokenUsage"] = map[string]any{
		"provider": usage.Provider, "inputTokens": usage.InputTokens,
		"outputTokens": usage.OutputTokens, "totalTokens": usage.TotalTokens,
	}
	return cdr, nil
}
