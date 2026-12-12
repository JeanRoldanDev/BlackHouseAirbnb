package db

import (
	"path/filepath"
	"testing"

	"github.com/JeanRoldanDev/BlackHouseAirbnb/internal/models"
)

func TestReplaceProximasDoesNotTouchReservas(t *testing.T) {
	dir := t.TempDir()
	store, err := Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.DB.Close()

	_, _, err = store.InsertLoadupWithReservas("paid.xlsx", []models.ParsedReservation{{
		StartDate: "2026-01-01", EndDate: "2026-01-03", StayDays: 2,
		ReservationNumber: "HMPAID1", AmountPaid: 100,
	}})
	if err != nil {
		t.Fatal(err)
	}

	first, err := store.ReplaceProximas([]models.ParsedProxima{{
		Date: "2026-12-05", ReservationCode: "HMPEND01A", Guest: "Diego",
		Amount: 420, ServiceFee: 12.6, CleaningFee: 45, PetFee: 0, Total: 477.6,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 1 {
		t.Fatalf("first replace len=%d", len(first))
	}

	second, err := store.ReplaceProximas([]models.ParsedProxima{
		{Date: "2026-12-02", ReservationCode: "HMPEND02B", Guest: "Valeria", Amount: 680, Total: 680},
		{Date: "2026-11-28", ReservationCode: "HMPEND03C", Guest: "Andrés", Amount: 310, Total: 310},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(second) != 2 {
		t.Fatalf("second replace len=%d", len(second))
	}

	listed, err := store.ListProximas()
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 2 {
		t.Fatalf("list proximas len=%d", len(listed))
	}

	n, err := store.CountReservas()
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("reservas should stay at 1, got %d", n)
	}
}
