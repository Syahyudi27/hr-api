package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hr-api/internal/handlers"
	"github.com/hr-api/internal/repositories"
	"github.com/hr-api/internal/services"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

func SetupRoutes(router *gin.Engine, db *gorm.DB){
	regionRepo := repositories.NewRegionRepository(db)
	regionService := services.NewRegionService(regionRepo)
	regionHandler := handlers.NewRegionHandler(regionService)

	countryRepo := repositories.NewCountryRepository(db)
	countryService := services.NewCountryService(countryRepo)
	countryHandler := handlers.NewCountryHandler(countryService)

	employeeRepo := repositories.NewEmployeeRepository(db)
	employeeService := services.NewEmployeeService(employeeRepo)
	employeeHandler := handlers.NewEmployeeHandler(employeeService)

	router.GET("/", helloworldHandler)

	//9.call basepath
	basePath := viper.GetString("SERVER.BASE_PATH")

	//8. grouping subroute with prefix /api
	api := router.Group(basePath)
	{
	// region routes endpoints
	regions := api.Group("/regions")
		{
		regions.GET("", regionHandler.GetRegions)
		regions.GET("/:id", regionHandler.GetRegionID)
		regions.GET("/countries", regionHandler.GetAllRegionWithCountry)
		regions.POST("", regionHandler.CreateRegion)
		regions.PUT("/:id", regionHandler.UpdateRegion)
		regions.DELETE("/:id", regionHandler.DeleteRegion)
		}
	
	country := api.Group("/country")
		{
			country.GET("", countryHandler.GetAllCountry)
			country.GET("/:id", countryHandler.GetCountryByID)
			country.POST("", countryHandler.CreateCountry)
			country.PUT("/:id", countryHandler.UpdateCountry)
			country.DELETE("/:id", countryHandler.DeleteCounty)
		}
	}

	employees := api.Group("/employees")
	{
		employees.GET("", employeeHandler.GetAllEmployee)
		employees.POST("", employeeHandler.CreateEmployee)
		employees.GET("/search", employeeHandler.SearchByName)
		employees.GET("/:id", employeeHandler.GetEmployeeByID)
		employees.PUT("/:id", employeeHandler.UpdateEmployee)
		employees.DELETE("/:id", employeeHandler.DeleteEmployee)
	}
}

func helloworldHandler(c *gin.Context){
	c.JSON(http.StatusOK, gin.H{
		"message": "Hello World",
		"status": "running",
	})
}