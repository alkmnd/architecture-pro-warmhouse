package handlers

import (
	"net/http"
	"strconv"
	"telemetry-service/db"
	"telemetry-service/models"

	"github.com/gin-gonic/gin"
)

func Register(r *gin.Engine) {
	r.GET("/telemetry/:device_id", func(c *gin.Context) {
		deviceID := c.Param("device_id")

		startStr := c.Query("start")
		endStr := c.Query("end")

		start, err := strconv.ParseInt(startStr, 10, 64)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "start is required"})
			return
		}

		end, err := strconv.ParseInt(endStr, 10, 64)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "end is required"})
			return
		}

		data, err := db.GetByDeviceIDWithinPeriod(deviceID, start, end)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if len(data) == 0 {
			c.JSON(http.StatusOK, []models.TelemetryData{})
			return
		}

		c.JSON(http.StatusOK, data)
	})
}
