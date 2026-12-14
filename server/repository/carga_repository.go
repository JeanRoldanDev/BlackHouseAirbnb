package repository

import (
	"github.com/JeanRoldanDev/BlackHouseAirbnb/server/model"
	"gorm.io/gorm"
)

// CargaRepository persists carga rows.
type CargaRepository struct {
	db *gorm.DB
}

func NewCargaRepository(db *gorm.DB) *CargaRepository {
	return &CargaRepository{db: db}
}

func (r *CargaRepository) Create(carga *model.Carga) error {
	return r.db.Create(carga).Error
}

func (r *CargaRepository) List() ([]model.Carga, error) {
	var items []model.Carga
	err := r.db.Order("id desc").Find(&items).Error
	if items == nil {
		items = []model.Carga{}
	}
	return items, err
}
