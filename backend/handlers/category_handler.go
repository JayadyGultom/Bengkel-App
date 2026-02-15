package handlers 

import ( 
	"gultom_motor/repositories"
	"net/http"
	
	"github.com/gin-gonic/gin"
)

func GetCategories(c *gin.Context){
	categories, err := repositories.GetAllCategories()

	if err != nil{
		c.JSON(http.StatusInternalServerError, gin.H{
			"status" : "error",
			"message" : "Failed to fetch cateogries",
			"data:": nil,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"message": "Categories retrieved successfully",
		"data": categories,
	})
}