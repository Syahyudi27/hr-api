package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hr-api/internal/models"
	"github.com/hr-api/internal/services"
)

type ReigionHandler struct {
	regionService services.RegionService
}

func NewRegionHandler(regionService services.RegionService) *ReigionHandler {
	return &ReigionHandler{
		regionService: regionService,
	}
}

func (h *ReigionHandler) GetRegions(c *gin.Context){
	regions, err := h.regionService.GetAllRegions(c.Request.Context())
	if err != nil{
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": true,
			"message": "Failed to fetch regions",
			"details": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": regions,
	})
}

func (h *ReigionHandler) GetRegionID(c *gin.Context){
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": true,
			"message": "Invalid Region ID",
		})
	}

	region, err := h.regionService.GetRegionByID(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": true,
			"message": "Region Not Found",
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": region,
	})
}

func (h *ReigionHandler) GetAllRegionWithCountry(c *gin.Context){
	regions, err := h.regionService.GetAllRegionsWithCountry(c.Request.Context())
	if err != nil {
	c.JSON(http.StatusInternalServerError, gin.H{
		"error": true,
		"message": "Failed to fetch regions",
		"details": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": regions,
	})
}

func (h *ReigionHandler) CreateRegion(c *gin.Context){
	var region models.Region
	err := c.ShouldBindBodyWithJSON(&region)
	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{
			"error": true,
			"message": "Failed to fetch regions",
			"details": err.Error(),
		})
		return
	}

	err = h.regionService.CreateRegion(c.Request.Context(), &region)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": true,
			"message": "Failed to create region",
			"details": err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusCreated, gin.H{
	"success": true,
	"message": "Region created successfully",
	"data": region,
	})
}

func (h *ReigionHandler) UpdateRegion(c *gin.Context){
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{
			"error": true,
			"message": "Invalid region id",
		})
		return
	}

	var region models.Region
	err = c.ShouldBindJSON(&region)
	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{
			"error": true,
			"message": "Invalid Input",
			"details": err.Error(),
		})
		return
	}

	region.RegionID = uint(id)

	err = h.regionService.UpdateRegion(c.Request.Context(), &region)
	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{
			"error": true,
			"message": "Failed To Update Region",
			"details": err.Error(),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Update Region Successfuly",
		"data": region,
	})
}

func (h *ReigionHandler) DeleteRegion(c *gin.Context){
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{
			"erros": true,
			"message": "Invalid Region Id",
		})
		return
	}

	err = h.regionService.DeleteRegion(c.Request.Context(), uint(id))
	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{
			"erros": true,
			"message": "Failed to delete region",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Region Deleted Successfuly",
	})
}
