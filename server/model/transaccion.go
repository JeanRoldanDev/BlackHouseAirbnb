package model

const (
	TypeReservation = "reservation"
	TypeResolution  = "resolution"
)

// Transaccion is one CSV row: a reservation or a resolution payment.
// The same confirmation code can exist once per type.
type Transaccion struct {
	ID             uint    `gorm:"primaryKey" json:"id"`
	CargaID        uint    `gorm:"column:carga_id;not null;index" json:"cargaId"`
	CodigoReserva  string  `gorm:"column:codigo_reserva;not null;uniqueIndex:idx_codigo_type" json:"codigoReserva"`
	Type           string  `gorm:"column:type;not null;default:reservation;uniqueIndex:idx_codigo_type" json:"type"`
	FechaInicio    string  `gorm:"column:fecha_inicio;not null" json:"fechaInicio"`
	FechaSalida    string  `gorm:"column:fecha_salida" json:"fechaSalida"`
	Noches         int     `gorm:"column:noches" json:"noches"`
	ValorPagado    float64 `gorm:"column:valor_pagado" json:"valorPagado"`
	TarifaServicio float64 `gorm:"column:tarifa_servicio" json:"tarifaServicio"`
	TarifaLimpieza float64 `gorm:"column:tarifa_limpieza" json:"tarifaLimpieza"`
	TarifaMascota  float64 `gorm:"column:tarifa_mascota" json:"tarifaMascota"`
	IngresosBrutos float64 `gorm:"column:ingresos_brutos" json:"ingresosBrutos"`
	Huesped        string  `gorm:"column:huesped" json:"huesped"`
	Total          float64 `gorm:"column:total" json:"total"`
	Estado         string  `gorm:"column:estado;not null;default:''" json:"estado"`
}

func (Transaccion) TableName() string { return "transacciones" }
