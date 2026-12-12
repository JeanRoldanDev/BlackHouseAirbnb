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

// Proxima is one pending (unpaid) transaction row in table proximas.
// Shape mirrors Pagado/Informes detail columns, plus Airbnb Tipo and Estado.
type Proxima struct {
	ID              int64   `json:"id"`
	Date            string  `json:"date"`
	ReservationCode string  `json:"reservationCode"`
	Guest           string  `json:"guest"`
	Amount          float64 `json:"amount"`
	ServiceFee      float64 `json:"serviceFee"`
	CleaningFee     float64 `json:"cleaningFee"`
	PetFee          float64 `json:"petFee"`
	Total           float64 `json:"total"`
	TransactionType string  `json:"transactionType"`
	Status          string  `json:"status"`
}

// ParsedProxima is a pending Excel row before persistence.
type ParsedProxima struct {
	Date            string
	ReservationCode string
	Guest           string
	Amount          float64
	ServiceFee      float64
	CleaningFee     float64
	PetFee          float64
	Total           float64
	TransactionType string
	Status          string
}
