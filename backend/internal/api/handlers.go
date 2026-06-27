package api

import (
	"net/http"
	"neta/internal/db"
	"neta/internal/model"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Scanner is the minimal interface handlers need from scanner.Manager.
type Scanner interface {
	Run(mode string)
	Status() model.ScanStatus
}

func GetHosts(d *db.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		hosts, err := d.GetHosts()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, hosts)
	}
}

func DeleteHost(d *db.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		if err := d.DeleteHost(id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func TriggerScan(mgr Scanner) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			Mode string `json:"mode"`
		}
		if err := c.ShouldBindJSON(&body); err != nil || body.Mode == "" {
			body.Mode = "fast"
		}
		go mgr.Run(body.Mode)
		c.JSON(http.StatusAccepted, gin.H{"mode": body.Mode})
	}
}

func GetScanStatus(mgr Scanner) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, mgr.Status())
	}
}

func GetLogs(d *db.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit := 100
		if l := c.Query("limit"); l != "" {
			if n, err := strconv.Atoi(l); err == nil && n > 0 {
				limit = n
			}
		}
		logs, err := d.GetLogs(limit)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, logs)
	}
}

var upgrader = newUpgrader()

func WSHandler(hub *Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}
		hub.register <- conn
		// keep connection open; unregister on disconnect
		go func() {
			defer func() { hub.unregister <- conn }()
			for {
				if _, _, err := conn.ReadMessage(); err != nil {
					return
				}
			}
		}()
	}
}
