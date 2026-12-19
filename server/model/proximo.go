package model

// Proximo is a temporary copy of one CSV, used only by the Próximos panel.
// Each upload from that panel replaces every row. It is not a carga and it
// does not change transacciones.
//
// No unique (codigo, type): pending exports keep every sheet row (same code
// can appear as Reserva + Ajuste, and tax lines may share an empty code).
type Proximo struct {
	ID             uint    `gorm:"primaryKey" json:"id"`
	CargaID        uint    `gorm:"column:carga_id;not null;index" json:"cargaId"`
	CodigoReserva  string  `gorm:"column:codigo_reserva;not null;index" json:"codigoReserva"`
	Type           string  `gorm:"column:type;not null;default:reservation;index" json:"type"`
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

func (Proximo) TableName() string { return "proximos" }
