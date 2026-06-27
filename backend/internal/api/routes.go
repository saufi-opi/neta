package api

import (
	"embed"
	"io/fs"
	"net/http"
	"neta/internal/db"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

func newUpgrader() websocket.Upgrader {
	return websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
}

func SetupRouter(d *db.DB, hub *Hub, mgr Scanner, staticFS embed.FS, machineIP, gatewayIP string) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	api := r.Group("/api")
	api.GET("/hosts", GetHosts(d))
	api.DELETE("/hosts/:id", DeleteHost(d))
	api.POST("/scan", TriggerScan(mgr))
	api.GET("/scan/status", GetScanStatus(mgr))
	api.GET("/logs", GetLogs(d))
	api.GET("/network/info", func(c *gin.Context) {
		c.JSON(200, gin.H{"machine_ip": machineIP, "gateway_ip": gatewayIP})
	})

	r.GET("/ws", WSHandler(hub))

	// Serve embedded frontend; strip the "static" prefix from the embed FS
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err)
	}
	fileServer := http.FileServer(http.FS(sub))
	r.NoRoute(func(c *gin.Context) {
		fileServer.ServeHTTP(c.Writer, c.Request)
	})

	return r
}
