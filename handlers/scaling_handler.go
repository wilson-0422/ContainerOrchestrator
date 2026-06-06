package handlers

import (
	"container-orchestrator/models"
	"container-orchestrator/services"
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ScalingHandler struct {
	scalingService *services.ScalingService
}

func NewScalingHandler(db *sql.DB) *ScalingHandler {
	return &ScalingHandler{scalingService: services.NewScalingService(db)}
}

func (h *ScalingHandler) ListPolicies(c *gin.Context) {
	policies, err := h.scalingService.GetAll()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Title": "错误", "Error": "加载弹性伸缩策略失败"})
		return
	}
	c.HTML(http.StatusOK, "scaling/list.html", gin.H{
		"Title":    "弹性伸缩策略",
		"Policies": policies,
	})
}

func (h *ScalingHandler) CreatePolicyPage(c *gin.Context) {
	c.HTML(http.StatusOK, "scaling/create.html", gin.H{"Title": "创建弹性伸缩策略"})
}

func (h *ScalingHandler) CreatePolicy(c *gin.Context) {
	serviceID, _ := strconv.ParseInt(c.PostForm("service_id"), 10, 64)
	minReplicas, _ := strconv.Atoi(c.PostForm("min_replicas"))
	maxReplicas, _ := strconv.Atoi(c.PostForm("max_replicas"))
	threshold, _ := strconv.ParseFloat(c.PostForm("threshold"), 64)

	p := &models.ScalingPolicy{
		ServiceID:   serviceID,
		Name:        c.PostForm("name"),
		PolicyType:  c.PostForm("policy_type"),
		MinReplicas: minReplicas,
		MaxReplicas: maxReplicas,
		Threshold:   threshold,
		Enabled:     c.PostForm("enabled") == "on",
	}

	_, err := h.scalingService.Create(p)
	if err != nil {
		c.HTML(http.StatusOK, "scaling/create.html", gin.H{
			"Title": "创建弹性伸缩策略",
			"Error": "创建策略失败: " + err.Error(),
		})
		return
	}

	c.Redirect(http.StatusFound, "/scaling")
}