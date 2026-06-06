package handlers

import (
	"container-orchestrator/services"
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type NodeHandler struct {
	nodeService *services.NodeService
}

func NewNodeHandler(db *sql.DB) *NodeHandler {
	return &NodeHandler{nodeService: services.NewNodeService(db)}
}

func (h *NodeHandler) ListNodes(c *gin.Context) {
	nodes, err := h.nodeService.GetAll()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Title": "错误", "Error": "加载节点列表失败"})
		return
	}
	c.HTML(http.StatusOK, "nodes/list.html", gin.H{
		"Title": "节点管理",
		"Nodes": nodes,
	})
}

func (h *NodeHandler) NodeDetail(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{"Title": "错误", "Error": "无效的节点ID"})
		return
	}

	node, err := h.nodeService.GetByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{"Title": "错误", "Error": "节点不存在"})
		return
	}

	c.HTML(http.StatusOK, "nodes/detail.html", gin.H{
		"Title": node.Name + " - 节点详情",
		"Node":  node,
	})
}