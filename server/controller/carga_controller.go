package controller

import (
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/JeanRoldanDev/BlackHouseAirbnb/server/service"
	"github.com/gin-gonic/gin"
)

// CargaController adapts HTTP to the carga service.
type CargaController struct {
	service *service.CargaService
	now     func() time.Time
}

func NewCargaController(svc *service.CargaService) *CargaController {
	return &CargaController{service: svc, now: time.Now}
}

type uploadResponse struct {
	Carga         any `json:"carga"`
	Transacciones any `json:"transacciones"`
	Omitidas      int `json:"omitidas"`
}

// UploadCSV POST /api/cargas — multipart field "file".
func (c *CargaController) UploadCSV(ctx *gin.Context) {
	file, header, err := ctx.Request.FormFile("file")
	if err != nil {
		writeError(ctx, http.StatusBadRequest, "falta el archivo (campo file)")
		return
	}
	defer file.Close()

	name := filepath.Base(header.Filename)
	if strings.ToLower(filepath.Ext(name)) != ".csv" {
		writeError(ctx, http.StatusBadRequest, "se espera un archivo CSV (.csv)")
		return
	}

	result, err := c.service.RegistrarCSV(io.LimitReader(file, 20<<20), c.now())
	if err != nil {
		if errors.Is(err, service.ErrArchivoInvalido) {
			writeError(ctx, http.StatusBadRequest, err.Error())
			return
		}
		writeError(ctx, http.StatusInternalServerError, "no se pudo guardar la carga")
		return
	}
	ctx.JSON(http.StatusCreated, uploadResponse{
		Carga:         result.Carga,
		Transacciones: result.Transacciones,
		Omitidas:      result.Omitidas,
	})
}

// ListCargas GET /api/cargas
func (c *CargaController) ListCargas(ctx *gin.Context) {
	items, err := c.service.ListCargas()
	if err != nil {
		writeError(ctx, http.StatusInternalServerError, "no se pudo listar las cargas")
		return
	}
	ctx.JSON(http.StatusOK, items)
}

type proximosResponse struct {
	Proximos      []any `json:"proximos"`
	Omitidas      int   `json:"omitidas"`
	Skipped       int   `json:"skipped"`
	SheetDataRows int   `json:"sheetDataRows"`
}

// UploadProximos POST /api/proximos — replaces the temporary Próximos table.
func (c *CargaController) UploadProximos(ctx *gin.Context) {
	file, header, err := ctx.Request.FormFile("file")
	if err != nil {
		writeError(ctx, http.StatusBadRequest, "falta el archivo (campo file)")
		return
	}
	defer file.Close()

	name := filepath.Base(header.Filename)
	if strings.ToLower(filepath.Ext(name)) != ".csv" {
		writeError(ctx, http.StatusBadRequest, "se espera un archivo CSV (.csv)")
		return
	}

	result, err := c.service.ReemplazarProximos(io.LimitReader(file, 20<<20))
	if err != nil {
		if errors.Is(err, service.ErrArchivoInvalido) {
			writeError(ctx, http.StatusBadRequest, err.Error())
			return
		}
		writeError(ctx, http.StatusInternalServerError, "no se pudo guardar próximos")
		return
	}
	rows := make([]any, len(result.Proximos))
	for i := range result.Proximos {
		rows[i] = result.Proximos[i]
	}
	ctx.JSON(http.StatusCreated, proximosResponse{
		Proximos:      rows,
		Omitidas:      result.Omitidas,
		Skipped:       result.Skipped,
		SheetDataRows: result.SheetDataRows,
	})
}

// ListProximos GET /api/proximos
func (c *CargaController) ListProximos(ctx *gin.Context) {
	items, err := c.service.ListProximos()
	if err != nil {
		writeError(ctx, http.StatusInternalServerError, "no se pudo listar próximos")
		return
	}
	ctx.JSON(http.StatusOK, items)
}

// ListTransacciones GET /api/transacciones
func (c *CargaController) ListTransacciones(ctx *gin.Context) {
	items, err := c.service.ListTransacciones()
	if err != nil {
		writeError(ctx, http.StatusInternalServerError, "no se pudo listar las transacciones")
		return
	}
	ctx.JSON(http.StatusOK, items)
}

func writeError(ctx *gin.Context, status int, message string) {
	ctx.JSON(status, gin.H{"error": message})
}
