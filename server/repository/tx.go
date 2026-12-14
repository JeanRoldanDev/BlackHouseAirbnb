package repository

import "gorm.io/gorm"

// Repos is the set of repositories bound to one database handle or transaction.
type Repos struct {
	Cargas        *CargaRepository
	Transacciones *TransaccionRepository
	Proximos      *ProximoRepository
}

// TxRunner runs business writes atomically and injects repositories bound to that transaction.
type TxRunner interface {
	Run(fn func(Repos) error) error
}

type gormTxRunner struct {
	db *gorm.DB
}

func NewTxRunner(db *gorm.DB) TxRunner {
	return &gormTxRunner{db: db}
}

func (g *gormTxRunner) Run(fn func(Repos) error) error {
	return g.db.Transaction(func(tx *gorm.DB) error {
		return fn(Repos{
			Cargas:        NewCargaRepository(tx),
			Transacciones: NewTransaccionRepository(tx),
			Proximos:      NewProximoRepository(tx),
		})
	})
}
