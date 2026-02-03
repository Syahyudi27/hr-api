package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hr-api/internal/domain/model"
	"github.com/hr-api/internal/services"
)

type EmployeeHandler struct {
	employeeService services.EmployeeService
}

func NewEmployeeHandler(employeeService services.EmployeeService) EmployeeHandler {
	return EmployeeHandler{
		employeeService: employeeService,
	}
}

func (e *EmployeeHandler) GetAllEmployee(c *gin.Context){
	employee, err := e.employeeService.GetAllEmployees(c.Request.Context())
	if err != nil{
		c.JSON(http.StatusInternalServerError, gin.H{
			"errors": true,
			"message": "failed to fetch employee",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": employee,
	})
}

func (e *EmployeeHandler) CreateEmployee(c *gin.Context){
	var employee model.Employee
	err := c.ShouldBindBodyWithJSON(&employee)
	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{
			"error": true,
			"message": "Failed To Fetch Employee",
		})
		return
	}

	err  = e.employeeService.CreateEmployee(c.Request.Context(), &employee)
	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{
			"error": true,
			"message": "Failed To Create Employee",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Employee created successfuly",
		"data": employee,
	})
}

func (e *EmployeeHandler) SearchByName(c *gin.Context) {
    lastName := c.Query("q")
    employee, err := e.employeeService.SearchLastName(c.Request.Context(), lastName)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "success": false,
            "message": err.Error(),
            "data":    nil,
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "success": true,
        "message": "Employee found successfully",
        "data":    employee,
    })
}

func (h *EmployeeHandler) GetEmployeeByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid employee ID",
			"data":    nil,
		})
		return
	}

	employee, err := h.employeeService.GetEmployeeByID(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Employee not found",
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Employee retrieved successfully",
		"data":    employee,
	})
}

func (h *EmployeeHandler) UpdateEmployee(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid ID",
			"data":    nil,
		})
		return
	}

	var employee model.Employee
	if err := c.ShouldBindJSON(&employee); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	employee.EmployeeID = int32(id)

	err = h.employeeService.UpdateEmployee(c.Request.Context(), &employee)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Employee updated successfully",
		"data":    employee,
	})
}

func (h *EmployeeHandler) DeleteEmployee(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid ID",
			"data":    nil,
		})
		return
	}

	err = h.employeeService.DeleteEmployee(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Employee deleted successfully",
		"data":    nil,
	})
}