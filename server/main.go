package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"

	"github.com/JeanRoldanDev/BlackHouseAirbnb/server/controller"
	"github.com/JeanRoldanDev/BlackHouseAirbnb/server/repository"
	"github.com/JeanRoldanDev/BlackHouseAirbnb/server/router"
	"github.com/JeanRoldanDev/BlackHouseAirbnb/server/service"
	"github.com/gin-gonic/gin"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	dbPath := flag.String("db", "data/blackhouse.db", "SQLite database path")
	flag.Parse()

	if err := os.MkdirAll(filepath.Dir(*dbPath), 0o755); err != nil {
		log.Fatalf("crear carpeta de datos: %v", err)
	}

	db, err := repository.Open(*dbPath)
	if err != nil {
		log.Fatalf("abrir base: %v", err)
	}

	cargas := repository.NewCargaRepository(db)
	transacciones := repository.NewTransaccionRepository(db)
	proximos := repository.NewProximoRepository(db)
	svc := service.NewCargaService(cargas, transacciones, proximos, repository.NewTxRunner(db))
	ctrl := controller.NewCargaController(svc)

	engine := gin.Default()
	engine.MaxMultipartMemory = 20 << 20
	router.Register(engine, ctrl)

	log.Printf("BlackHouse API en %s (sqlite=%s)", *addr, *dbPath)
	if err := engine.Run(*addr); err != nil {
		log.Fatal(err)
	}
}
