package router

import (
	"net/http"

	"github.com/JeanRoldanDev/BlackHouseAirbnb/server/controller"
	"github.com/gin-gonic/gin"
)

// Register wires URL routes to the controller. The controller calls the service.
func Register(engine *gin.Engine, cargas *controller.CargaController) {
	engine.Use(cors())
	api := engine.Group("/api")
	api.POST("/cargas", cargas.UploadCSV)
	api.GET("/cargas", cargas.ListCargas)
	api.GET("/transacciones", cargas.ListTransacciones)
	api.POST("/proximos", cargas.UploadProximos)
	api.GET("/proximos", cargas.ListProximos)
}

func cors() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Header("Access-Control-Allow-Origin", "*")
		ctx.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		ctx.Header("Access-Control-Allow-Headers", "Content-Type")
		if ctx.Request.Method == http.MethodOptions {
			ctx.AbortWithStatus(http.StatusNoContent)
			return
		}
		ctx.Next()
	}
}
