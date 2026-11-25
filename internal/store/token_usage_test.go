// SPDX-License-Identifier: Apache-2.0

package store

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCallTokenUsageSurvivesHumanCDRRewrite(t *testing.T) {
	ledger, _, _ := workspaceStore(t)
	ctx := t.Context()
	start := time.Now().Add(-time.Minute)
	callID := uuid.Must(uuid.NewV7())
	row := CDR{
		CallID: callID, StartedAt: start, EndedAt: start.Add(20 * time.Second),
		CallType: "INBOUND", Status: CDRStatusAnswered,
	}
	if err := ledger.InsertCDR(ctx, row); err != nil {
		t.Fatal(err)
	}
	detail, err := ledger.GetCDRDetail(ctx, callID)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := detail.Tech["aiTokenUsage"]; ok {
		t.Fatal("historical call showed usage")
	}
	if err := ledger.SaveCallTokenUsage(ctx, callID, "doubao", 127, 42, 169); err != nil {
		t.Fatal(err)
	}
	row.EndedAt = start.Add(50 * time.Second)
	row.Tech = map[string]any{"other": "human leg"}
	if err := ledger.InsertCDR(ctx, row); err != nil {
		t.Fatal(err)
	}
	detail, err = ledger.GetCDRDetail(ctx, callID)
	if err != nil {
		t.Fatal(err)
	}
	usage, ok := detail.Tech["aiTokenUsage"].(map[string]any)
	if !ok || usage["inputTokens"] != int64(127) || usage["outputTokens"] != int64(42) ||
		usage["totalTokens"] != int64(169) || detail.Tech["other"] != "human leg" {
		t.Fatalf("rewritten detail tech = %#v", detail.Tech)
	}
	plain, err := ledger.GetCDR(ctx, callID)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := plain.Tech["aiTokenUsage"]; ok {
		t.Fatal("detail-only usage leaked into the shared CDR")
	}
}
