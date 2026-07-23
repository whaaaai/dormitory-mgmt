package routes

import (
	"dormitory-mgmt/config"
	"dormitory-mgmt/handlers"
	"dormitory-mgmt/middleware"

	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine, cfg *config.Config) {
	h := handlers.New(cfg)

	r.Static("/static", "./static")
	r.LoadHTMLGlob("templates/*")

	r.GET("/", func(c *gin.Context) {
		c.Redirect(302, "/login")
	})
	r.GET("/login", func(c *gin.Context) {
		c.HTML(200, "login.html", nil)
	})
	r.GET("/dashboard", func(c *gin.Context) {
		c.HTML(200, "dashboard.html", nil)
	})
	r.GET("/students", func(c *gin.Context) {
		c.HTML(200, "students.html", nil)
	})
	r.GET("/buildings", func(c *gin.Context) {
		c.HTML(200, "buildings.html", nil)
	})
	r.GET("/rooms", func(c *gin.Context) {
		c.HTML(200, "rooms.html", nil)
	})
	r.GET("/allocations", func(c *gin.Context) {
		c.HTML(200, "allocations.html", nil)
	})
	r.GET("/repairs", func(c *gin.Context) {
		c.HTML(200, "repairs.html", nil)
	})

	api := r.Group("/api")
	{
		api.POST("/login", h.Login)

		auth := api.Group("", middleware.AuthRequired(cfg))
		{
			auth.GET("/dashboard", h.Dashboard)

			auth.GET("/students", h.ListStudents)
			auth.GET("/students/:id", h.GetStudent)
			auth.POST("/students", h.CreateStudent)
			auth.PUT("/students/:id", h.UpdateStudent)
			auth.DELETE("/students/:id", h.DeleteStudent)

			auth.GET("/buildings", h.ListBuildings)
			auth.POST("/buildings", h.CreateBuilding)
			auth.PUT("/buildings/:id", h.UpdateBuilding)
			auth.DELETE("/buildings/:id", h.DeleteBuilding)

			auth.GET("/rooms", h.ListRooms)
			auth.POST("/rooms", h.CreateRoom)
			auth.PUT("/rooms/:id", h.UpdateRoom)
			auth.DELETE("/rooms/:id", h.DeleteRoom)

			auth.GET("/allocations", h.ListAllocations)
			auth.POST("/allocations", h.CreateAllocation)
			auth.PUT("/allocations/:id/checkout", h.CheckoutAllocation)

			auth.GET("/repairs", h.ListRepairs)
			auth.POST("/repairs", h.CreateRepair)
			auth.PUT("/repairs/:id/status", h.UpdateRepairStatus)
			auth.DELETE("/repairs/:id", h.DeleteRepair)
		}
	}
}
