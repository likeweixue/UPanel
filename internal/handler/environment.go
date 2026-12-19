package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"upanel/internal/service"
)

// EnvironmentHandler 运行环境接口
type EnvironmentHandler struct {
	service *service.EnvironmentService
	err     error
}

func NewEnvironmentHandler() (*EnvironmentHandler, error) {
	s, err := service.NewEnvironmentService()
	return &EnvironmentHandler{service: s, err: err}, nil
}

func (h *EnvironmentHandler) Close() error {
	if h.service != nil {
		return h.service.Close()
	}
	return nil
}

func (h *EnvironmentHandler) unavailable(c *gin.Context) bool {
	if h.err != nil || h.service == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Docker 未连接，运行环境功能暂不可用",
			"code":  "docker_unavailable",
		})
		return true
	}
	return false
}

// Catalog 运行环境目录（类型/版本/镜像源/扩展）
func (h *EnvironmentHandler) Catalog(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"data": service.EnvCatalogPublic()})
}

// List 已安装运行环境
func (h *EnvironmentHandler) List(c *gin.Context) {
	if h.service == nil {
		c.JSON(http.StatusOK, gin.H{"data": []interface{}{}})
		return
	}
	list, err := h.service.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

// Install 安装运行环境（异步任务）
func (h *EnvironmentHandler) Install(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	var req service.InstallEnvRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数有误: " + err.Error()})
		return
	}
	id, err := h.service.StartInstall(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"data": gin.H{"taskId": id}, "message": "安装任务已启动"})
}

// InstallStatus 查询安装任务状态
func (h *EnvironmentHandler) InstallStatus(c *gin.Context) {
	task, ok := service.GetEnvInstallTask(c.Param("id"))
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "安装任务不存在或已过期"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": task})
}

// Delete 卸载运行环境
func (h *EnvironmentHandler) Delete(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	name := strings.TrimSpace(c.Param("name"))
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "环境名称不能为空"})
		return
	}
	if err := h.service.DeleteEnv(name); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已卸载"})
}
