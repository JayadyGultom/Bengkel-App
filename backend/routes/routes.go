package router 

import (
	"gultom_motor/handlers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	router := gin.Default() 

	router.Use(cors.New(cors.Config{
		AllowOrigins:	 []string{"http://localhost:5173", "http://localhost:3000"},
		AllowMethods:    []string{"GET", "POST", "PUT","PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:    []string{"origin", "Content=Type", "Authorization"},
		AllowCredentials: true,
	}))

	api := router.Group("/api")
	{
		categories := api.Group("/categories")
		{
			categories.GET("", handlers.GetCategories)
		}
	}
	return router
}