package api

import "testing"

func TestNormalizeNoteForDedup(t *testing.T) {
	got1 := normalizeNoteForDedup("QRIS BRIMO Kopi Kenangan 123456789 DB")
	got2 := normalizeNoteForDedup("Kopi Kenangan")
	if got1 != got2 {
		t.Fatalf("expected %q == %q", got1, got2)
	}
}

func TestIsSameMerchantNote(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"QRIS WARUNG SOTO PAK BUDI", "Warung Soto Pak Budi", true},
		{"Transfer ke Dwi Oktavian Nur Via Brimo", "Dwi Oktavian Nur", true},
		{"Kopi Kenangan", "Warteg Bahari", false},
		{"Listrik PLN 1234567890", "PLN", false},
		{"Token Listrik PLN", "Pembayaran Listrik PLN", true},
	}

	for _, tc := range cases {
		na := normalizeNoteForDedup(tc.a)
		nb := normalizeNoteForDedup(tc.b)
		if got := isSameMerchantNote(na, nb); got != tc.want {
			t.Errorf("isSameMerchantNote(%q -> %q, %q -> %q) = %v, want %v", tc.a, na, tc.b, nb, got, tc.want)
		}
	}
}

func TestCompatibleTxDirection(t *testing.T) {
	if !compatibleTxDirection("expense", "transfer") {
		t.Error("expected expense and transfer to be compatible directions")
	}
	if compatibleTxDirection("expense", "income") {
		t.Error("expected expense and income to be incompatible")
	}
}
