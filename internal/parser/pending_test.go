package parser

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParsePendingFixture(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "airbnb-pending.xlsx")
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	defer f.Close()

	rows, err := ParsePending(f)
	if err != nil {
		t.Fatalf("ParsePending: %v", err)
	}
	if len(rows) != 4 {
		t.Fatalf("want 4 rows, got %d", len(rows))
	}
	first := rows[0]
	if first.ReservationCode != "HMPEND01A" {
		t.Errorf("code=%q", first.ReservationCode)
	}
	if first.Date != "2026-12-05" {
		t.Errorf("date=%q", first.Date)
	}
	if first.Guest != "Diego Castro" {
		t.Errorf("guest=%q", first.Guest)
	}
	if first.Amount != 420 || first.ServiceFee != 12.6 || first.Total != 477.6 {
		t.Errorf("amounts amount=%v service=%v total=%v", first.Amount, first.ServiceFee, first.Total)
	}
}

func TestDetectPendingFilename(t *testing.T) {
	cases := map[string]bool{
		"Airbnb pending.xlsx":     true,
		"airbnb_pending_2026.xlsx": true,
		"upcoming-earnings.xlsx":  true,
		"sample-cbv.xlsx":         false,
		"cbv-noviembre.xlsx":      false,
	}
	for name, want := range cases {
		if got := DetectPendingFilename(name); got != want {
			t.Errorf("%q: got %v want %v", name, got, want)
		}
	}
}
