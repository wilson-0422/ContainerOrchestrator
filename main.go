package main

import (
	"container-orchestrator/config"
	"container-orchestrator/database"
	"container-orchestrator/handlers"
	"container-orchestrator/middleware"
	"container-orchestrator/seed"
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db, err := database.InitDB(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	defer db.Close()

	seed.Run()

	authHandler := handlers.NewAuthHandler(db)
	clusterHandler := handlers.NewClusterHandler(db)
	nodeHandler := handlers.NewNodeHandler(db)
	serviceHandler := handlers.NewServiceHandler(db)
	deployHandler := handlers.NewDeploymentHandler(db)
	scalingHandler := handlers.NewScalingHandler(db)
	metricHandler := handlers.NewMetricHandler(db)
	dashboardHandler := handlers.NewDashboardHandler(db)

	router := gin.Default()
	router.Use(middleware.LoggerMiddleware())
	router.Static("/static", "./static")
	router.LoadHTMLGlob("templates/**/*")

	router.GET("/login", authHandler.LoginPage)
	router.POST("/login", authHandler.Login)
	router.GET("/logout", authHandler.Logout)

	auth := router.Group("/")
	auth.Use(middleware.AuthMiddleware())
	{
		auth.GET("/", dashboardHandler.Index)

		auth.GET("/clusters", clusterHandler.ListClusters)
		auth.GET("/clusters/create", clusterHandler.CreateClusterPage)
		auth.POST("/clusters/create", clusterHandler.CreateCluster)
		auth.GET("/clusters/:id", clusterHandler.ClusterDetail)

		auth.GET("/nodes", nodeHandler.ListNodes)
		auth.GET("/nodes/:id", nodeHandler.NodeDetail)

		auth.GET("/services", serviceHandler.ListServices)
		auth.GET("/services/create", serviceHandler.CreateServicePage)
		auth.POST("/services/create", serviceHandler.CreateService)
		auth.GET("/services/:id", serviceHandler.ServiceDetail)

		auth.GET("/deployments", deployHandler.ListDeployments)
		auth.GET("/deployments/create", deployHandler.CreateDeploymentPage)
		auth.POST("/deployments/create", deployHandler.CreateDeployment)
		auth.GET("/deployments/:id", deployHandler.DeploymentDetail)

		auth.GET("/scaling", scalingHandler.ListPolicies)
		auth.GET("/scaling/create", scalingHandler.CreatePolicyPage)
		auth.POST("/scaling/create", scalingHandler.CreatePolicy)

		auth.GET("/metrics", metricHandler.ListMetrics)

		auth.GET("/dashboard", dashboardHandler.Dashboard)
	}

	port := cfg.ServerPort
	if p := os.Getenv("PORT"); p != "" {
		port = p
	}
	log.Printf("容器编排管理平台启动在 http://localhost:%s", port)
	router.Run(":" + port)
}