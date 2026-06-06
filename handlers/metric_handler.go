package handlers

import (
	"container-orchestrator/services"
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

type MetricHandler struct {
	metricService *services.MetricService
}

func NewMetricHandler(db *sql.DB) *MetricHandler {
	return &MetricHandler{metricService: services.NewMetricService(db)}
}

func (h *MetricHandler) ListMetrics(c *gin.Context) {
	metrics, err := h.metricService.GetAll()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Title": "错误", "Error": "加载资源指标失败"})
		return
	}
	c.HTML(http.StatusOK, "metrics/list.html", gin.H{
		"Title":   "资源监控",
		"Metrics": metrics,
	})
}