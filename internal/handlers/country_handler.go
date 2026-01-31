package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hr-api/internal/models"
	"github.com/hr-api/internal/services"
)

type CountryHandler struct {
	countryService services.CountryService
}

func NewCountryHandler(countryService services.CountryService) *CountryHandler{
	return &CountryHandler{
		countryService: countryService,
	}
}

var err error

func (h *CountryHandler) GetAllCountry(c *gin.Context){
	country, err := h.countryService.GetAllCountry(c.Request.Context())
	if err != nil{
		c.JSON(http.StatusInternalServerError, gin.H{
			"erros": true,
			"message": "Failed to ferch Country",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": country,
	})
}


func (h *CountryHandler) GetCountryByID(c *gin.Context){
	id := c.Param("id")
	if id == ""{
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": true,
			"message": "Invalid Country ID",
		})
		return
	}

	country, err := h.countryService.GetCountryByID(c.Request.Context(), id)
	if err != nil{
		c.JSON(http.StatusNotFound, gin.H{
			"error": true,
			"message": "Country Not Found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": country,
	})
}

func (h *CountryHandler) CreateCountry(c *gin.Context){
	var country models.Country
	err := c.ShouldBindBodyWithJSON(&country)
	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{
			"error": true,
			"message": "Failed To Fetch Country",
		})
		return
	}

	err  = h.countryService.CreateCountry(c.Request.Context(), &country)
	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{
			"error": true,
			"message": "Failed To Create Country",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data": country,
	})
}

func (h *CountryHandler) UpdateCountry(c *gin.Context){
	id := c.Param("id")
	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{
			"error": true,
			"message": "Invalid Country ID",
		})
		return
	}

	var country models.Country
	err = c.ShouldBindJSON(&country)
	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{
			"error": true,
			"message": "Invalid input",
			"details": err.Error(),
		})
		return
	}

	country.CountryID = id
	err = h.countryService.UpdateCountry(c.Request.Context(), &country)
	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{
			"error": true,
			"message": "Failed To Update Country",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Update Country Successfuly",
		"data": country,
	})
}

func (h *CountryHandler) DeleteCounty(c *gin.Context){
	id := c.Param("id")
	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{
			"erros": true,
			"message": "Invalid Country Id",
		})
		return
	}

	err = h.countryService.DeleteCountry(c.Request.Context(), id)
	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{
			"erros": true,
			"message": "Failed to delete Country",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Country Deleted Successfuly",
	})
}