// SPDX-License-Identifier: Apache-2.0

package provider

// TokenUsage is cumulative usage reported by a provider during one session.
type TokenUsage struct {
	InputTokens  int64
	OutputTokens int64
	TotalTokens  int64
}

// TokenUsageReporter is implemented only by sessions that report usage.
// A false result distinguishes absent usage from an explicit report of zero.
type TokenUsageReporter interface {
	TokenUsage() (TokenUsage, bool)
}
