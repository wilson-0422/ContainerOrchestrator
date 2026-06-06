package handlers

import (
	"container-orchestrator/services"
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	clusterService  *services.ClusterService
	nodeService     *services.NodeService
	serviceService  *services.ServiceService
	deployService   *services.DeploymentService
	scalingService  *services.ScalingService
	metricService   *services.MetricService
}

func NewDashboardHandler(db *sql.DB) *DashboardHandler {
	return &DashboardHandler{
		clusterService:  services.NewClusterService(db),
		nodeService:     services.NewNodeService(db),
		serviceService:  services.NewServiceService(db),
		deployService:   services.NewDeploymentService(db),
		scalingService:  services.NewScalingService(db),
		metricService:   services.NewMetricService(db),
	}
}

func (h *DashboardHandler) Index(c *gin.Context) {
	c.Redirect(http.StatusFound, "/dashboard")
}

func (h *DashboardHandler) Dashboard(c *gin.Context) {
	clusterCount, _ := h.clusterService.GetCount()
	nodeCount, _ := h.nodeService.GetCount()
	serviceCount, _ := h.serviceService.GetCount()
	deployCount, _ := h.deployService.GetCount()
	policyCount, _ := h.scalingService.GetCount()

	avgCPU, _ := h.metricService.GetAverageCPU()
	avgMem, _ := h.metricService.GetAverageMemory()
	totalPods, _ := h.metricService.GetTotalPods()
	totalCPU, _ := h.clusterService.GetTotalCPU()
	totalMem, _ := h.clusterService.GetTotalMemory()

	clusters, _ := h.clusterService.GetAll()

	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"Title":        "仪表盘",
		"ClusterCount": clusterCount,
		"NodeCount":    nodeCount,
		"ServiceCount": serviceCount,
		"DeployCount":  deployCount,
		"PolicyCount":  policyCount,
		"AvgCPU":       avgCPU,
		"AvgMemory":    avgMem,
		"TotalPods":    totalPods,
		"TotalCPU":     totalCPU,
		"TotalMemory":  totalMem,
		"Clusters":     clusters,
	})
}