package handlers

import (
	"container-orchestrator/models"
	"container-orchestrator/services"
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ServiceHandler struct {
	serviceSvc *services.ServiceService
}

func NewServiceHandler(db *sql.DB) *ServiceHandler {
	return &ServiceHandler{serviceSvc: services.NewServiceService(db)}
}

func (h *ServiceHandler) ListServices(c *gin.Context) {
	services, err := h.serviceSvc.GetAll()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Title": "错误", "Error": "加载服务列表失败"})
		return
	}
	c.HTML(http.StatusOK, "services/list.html", gin.H{
		"Title":    "服务管理",
		"Services": services,
	})
}

func (h *ServiceHandler) CreateServicePage(c *gin.Context) {
	c.HTML(http.StatusOK, "services/create.html", gin.H{"Title": "创建服务"})
}

func (h *ServiceHandler) CreateService(c *gin.Context) {
	clusterID, _ := strconv.ParseInt(c.PostForm("cluster_id"), 10, 64)
	port, _ := strconv.Atoi(c.PostForm("port"))
	replicas, _ := strconv.Atoi(c.PostForm("replicas"))

	svc := &models.Service{
		ClusterID:   clusterID,
		Name:        c.PostForm("name"),
		Image:       c.PostForm("image"),
		Port:        port,
		Replicas:    replicas,
		Status:      c.PostForm("status"),
		ServiceType: c.PostForm("service_type"),
	}

	_, err := h.serviceSvc.Create(svc)
	if err != nil {
		c.HTML(http.StatusOK, "services/create.html", gin.H{
			"Title": "创建服务",
			"Error": "创建服务失败: " + err.Error(),
		})
		return
	}

	c.Redirect(http.StatusFound, "/services")
}

func (h *ServiceHandler) ServiceDetail(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{"Title": "错误", "Error": "无效的服务ID"})
		return
	}

	svc, err := h.serviceSvc.GetByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{"Title": "错误", "Error": "服务不存在"})
		return
	}

	c.HTML(http.StatusOK, "services/detail.html", gin.H{
		"Title":   svc.Name + " - 服务详情",
		"Service": svc,
	})
}