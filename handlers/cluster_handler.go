package handlers

import (
	"container-orchestrator/models"
	"container-orchestrator/services"
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ClusterHandler struct {
	clusterService *services.ClusterService
}

func NewClusterHandler(db *sql.DB) *ClusterHandler {
	return &ClusterHandler{clusterService: services.NewClusterService(db)}
}

func (h *ClusterHandler) ListClusters(c *gin.Context) {
	clusters, err := h.clusterService.GetAll()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Title": "错误", "Error": "加载集群列表失败"})
		return
	}
	c.HTML(http.StatusOK, "clusters/list.html", gin.H{
		"Title":    "集群管理",
		"Clusters": clusters,
	})
}

func (h *ClusterHandler) CreateClusterPage(c *gin.Context) {
	c.HTML(http.StatusOK, "clusters/create.html", gin.H{"Title": "创建集群"})
}

func (h *ClusterHandler) CreateCluster(c *gin.Context) {
	cpuTotal, _ := strconv.ParseFloat(c.PostForm("cpu_total"), 64)
	memTotal, _ := strconv.ParseFloat(c.PostForm("memory_total"), 64)
	nodeCount, _ := strconv.Atoi(c.PostForm("node_count"))

	cluster := &models.Cluster{
		Name:        c.PostForm("name"),
		Region:      c.PostForm("region"),
		Version:     c.PostForm("version"),
		Status:      c.PostForm("status"),
		NodeCount:   nodeCount,
		CPUTotal:    cpuTotal,
		MemoryTotal: memTotal,
		Description: c.PostForm("description"),
	}

	_, err := h.clusterService.Create(cluster)
	if err != nil {
		c.HTML(http.StatusOK, "clusters/create.html", gin.H{
			"Title": "创建集群",
			"Error": "创建集群失败: " + err.Error(),
		})
		return
	}

	c.Redirect(http.StatusFound, "/clusters")
}

func (h *ClusterHandler) ClusterDetail(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{"Title": "错误", "Error": "无效的集群ID"})
		return
	}

	cluster, err := h.clusterService.GetByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{"Title": "错误", "Error": "集群不存在"})
		return
	}

	c.HTML(http.StatusOK, "clusters/detail.html", gin.H{
		"Title":   cluster.Name + " - 集群详情",
		"Cluster": cluster,
	})
}