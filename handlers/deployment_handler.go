package handlers

import (
	"container-orchestrator/models"
	"container-orchestrator/services"
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type DeploymentHandler struct {
	deployService *services.DeploymentService
}

func NewDeploymentHandler(db *sql.DB) *DeploymentHandler {
	return &DeploymentHandler{deployService: services.NewDeploymentService(db)}
}

func (h *DeploymentHandler) ListDeployments(c *gin.Context) {
	deployments, err := h.deployService.GetAll()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Title": "错误", "Error": "加载部署列表失败"})
		return
	}
	c.HTML(http.StatusOK, "deployments/list.html", gin.H{
		"Title":       "部署管理",
		"Deployments": deployments,
	})
}

func (h *DeploymentHandler) CreateDeploymentPage(c *gin.Context) {
	c.HTML(http.StatusOK, "deployments/create.html", gin.H{"Title": "创建部署"})
}

func (h *DeploymentHandler) CreateDeployment(c *gin.Context) {
	serviceID, _ := strconv.ParseInt(c.PostForm("service_id"), 10, 64)
	clusterID, _ := strconv.ParseInt(c.PostForm("cluster_id"), 10, 64)
	replicas, _ := strconv.Atoi(c.PostForm("replicas"))
	readyReplicas, _ := strconv.Atoi(c.PostForm("ready_replicas"))

	d := &models.Deployment{
		ServiceID:     serviceID,
		ClusterID:     clusterID,
		Name:          c.PostForm("name"),
		Version:       c.PostForm("version"),
		Replicas:      replicas,
		ReadyReplicas: readyReplicas,
		Status:        c.PostForm("status"),
		Strategy:      c.PostForm("strategy"),
	}

	_, err := h.deployService.Create(d)
	if err != nil {
		c.HTML(http.StatusOK, "deployments/create.html", gin.H{
			"Title": "创建部署",
			"Error": "创建部署失败: " + err.Error(),
		})
		return
	}

	c.Redirect(http.StatusFound, "/deployments")
}

func (h *DeploymentHandler) DeploymentDetail(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{"Title": "错误", "Error": "无效的部署ID"})
		return
	}

	deploy, err := h.deployService.GetByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{"Title": "错误", "Error": "部署不存在"})
		return
	}

	c.HTML(http.StatusOK, "deployments/detail.html", gin.H{
		"Title":      deploy.Name + " - 部署详情",
		"Deployment": deploy,
	})
}