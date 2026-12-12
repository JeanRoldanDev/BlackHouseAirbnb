package models

// Loadup is one uploaded CBV file summary.
type Loadup struct {
	ID                int64   `json:"id"`
	UploadedAt        string  `json:"uploadedAt"`
	FileName          string  `json:"fileName"`
	ReservationCount  int     `json:"reservationCount"`
	FileTotal         float64 `json:"fileTotal"`
}

// Reserva is one immutable reservation row linked to a loadup.
type Reserva struct {
	ID                 int64   `json:"id"`
	LoadupID           int64   `json:"loadupId"`
	StartDate          string  `json:"startDate"`
	EndDate            string  `json:"endDate"`
	StayDays           int     `json:"stayDays"`
	ReservationNumber  string  `json:"reservationNumber"`
	AmountPaid         float64 `json:"amountPaid"`
}

// ParsedReservation is a row extracted from a CBV Excel before persistence.
type ParsedReservation struct {
	StartDate         string
	EndDate           string
	StayDays          int
	ReservationNumber string
	AmountPaid        float64
}
