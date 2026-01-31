package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hr-api/internal/handlers"
	"github.com/hr-api/internal/repositories"
	"github.com/hr-api/internal/services"
	"github.com/hr-api/pkg/database"
)

func main() {
	// set dsn db config
	db, err := database.SetupDB()
	if err != nil{
		log.Fatal("Failed to connect db:%w", err)
	}

	// 1.1 init auto migrate
	database.InitAutoMigrate(db)

	//2. setup route
	router := gin.Default()

	regionRepo := repositories.NewRegionRepository(db)
	regionService := services.NewRegionService(regionRepo)
	regionHandler := handlers.NewRegionHandler(regionService)

	countryRepo := repositories.NewCountryRepository(db)
	countryService := services.NewCountryService(countryRepo)
	countryHandler := handlers.NewCountryHandler(countryService)

	//3 call handler
	router.GET("/", helloworldHandler)

	//8. grouping subroute with prefix /api
	api := router.Group("/api")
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
	log.Println("server starting on port :8080")

	//4 run webserver
	router.Run(":8080")

}

func helloworldHandler(c *gin.Context){
	c.JSON(http.StatusOK, gin.H{
		"message": "Hello World",
		"status": "running",
	})
}