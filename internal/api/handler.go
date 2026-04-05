package api

import (
	"net/http"
	"thermal-printing-service/internal/escpos"
	"thermal-printing-service/internal/printer"

	"github.com/gin-gonic/gin"
)

// PrintHandler handles incoming print requests.
type PrintHandler struct {
	PrinterType string
	Address     string
}

// Print executes a print job.
func (h *PrintHandler) Print(c *gin.Context) {
	var job escpos.PrintJob
	if err := c.ShouldBindJSON(&job); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var p printer.Printer
	var err error

	if h.PrinterType == "network" {
		p, err = printer.NewNetworkPrinter(h.Address)
	} else if h.PrinterType == "cups" {
		p, err = printer.NewCUPSPrinter(h.Address)
	} else {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unsupported printer type"})
		return
	}

	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Could not connect to printer: " + err.Error()})
		return
	}
	defer p.Close()

	if err := escpos.Process(job, p); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process print job: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

// Health checks the health of the service.
func (h *PrintHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "UP"})
}
