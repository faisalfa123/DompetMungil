package api

import (
	"math"
	"regexp"
	"strings"
)

var (
	dedupNonAlphaRe = regexp.MustCompile(`[^a-z0-9\s]`)
	dedupNoiseRe    = regexp.MustCompile(`\b(qris|qrisms|qristrf|brimo|briva|livin|wondr|mybca|klikbca|trsf|transfer|e-banking|mbanking|pembayaran|bayar|ke|dari|via|atm|db|dr|cr|debit|debet|kredit|credit|id|ref|no|rp|idr|ftscy)\b`)
	dedupLongNumRe  = regexp.MustCompile(`\b\d{6,}\b`)
	dedupSpaceRe    = regexp.MustCompile(`\s+`)
)

func normalizeNoteForDedup(note string) string {
	s := strings.ToLower(note)
	s = dedupNonAlphaRe.ReplaceAllString(s, " ")
	s = dedupNoiseRe.ReplaceAllString(s, " ")
	s = dedupLongNumRe.ReplaceAllString(s, " ")
	s = dedupSpaceRe.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func isSameMerchantNote(normA, normB string) bool {
	if normA == "" && normB == "" {
		return true
	}
	if normA == "" || normB == "" {
		return false
	}
	if normA == normB {
		return true
	}
	if len(normA) >= 4 && len(normB) >= 4 && (strings.Contains(normA, normB) || strings.Contains(normB, normA)) {
		return true
	}

	tokA := make(map[string]struct{})
	for _, w := range strings.Fields(normA) {
		if len(w) >= 2 {
			tokA[w] = struct{}{}
		}
	}
	tokB := make(map[string]struct{})
	for _, w := range strings.Fields(normB) {
		if len(w) >= 2 {
			tokB[w] = struct{}{}
		}
	}
	if len(tokA) == 0 || len(tokB) == 0 {
		return false
	}

	shared := 0
	for w := range tokA {
		if _, ok := tokB[w]; ok {
			shared++
		}
	}
	union := len(tokA) + len(tokB) - shared
	return union > 0 && float64(shared)/float64(union) >= 0.55
}

func compatibleTxDirection(typeA, typeB string) bool {
	if typeA == typeB {
		return true
	}
	return (typeA == "expense" || typeA == "transfer") && (typeB == "expense" || typeB == "transfer")
}

func sameRoundedAmount(a, b float64) bool {
	return math.Round(a) == math.Round(b)
}
