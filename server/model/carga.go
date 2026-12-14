package model

// Carga is one CSV upload summary.
// NumeroReservas and Total count only reservation codes that were not already stored.
type Carga struct {
	ID             uint    `gorm:"primaryKey" json:"id"`
	NumeroReservas int     `gorm:"column:numero_reservas;not null" json:"numeroReservas"`
	Fecha          string  `gorm:"column:fecha;not null" json:"fecha"`
	Total          float64 `gorm:"column:total;not null" json:"total"`
}

func (Carga) TableName() string { return "carga" }
