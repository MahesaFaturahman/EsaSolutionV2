package handlers

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "your_project/server/api/models"
)

// GetServices retrieves all services
func GetServices(c *gin.Context) {
    services := []models.Service{
        // Sample data, replace with actual data retrieval logic
        {ID: 1, Name: "Service 1", Description: "Description for Service 1"},
        {ID: 2, Name: "Service 2", Description: "Description for Service 2"},
    }
    c.JSON(http.StatusOK, services)
}

// GetService retrieves a service by ID
func GetService(c *gin.Context) {
    id := c.Param("id")
    // Logic to retrieve service by ID goes here
    service := models.Service{ID: 1, Name: "Service 1", Description: "Description for Service 1"} // Sample data
    c.JSON(http.StatusOK, service)
}

// CreateService creates a new service
func CreateService(c *gin.Context) {
    var newService models.Service
    if err := c.ShouldBindJSON(&newService); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    // Logic to save the new service goes here
    c.JSON(http.StatusCreated, newService)
}

// UpdateService updates an existing service
func UpdateService(c *gin.Context) {
    id := c.Param("id")
    var updatedService models.Service
    if err := c.ShouldBindJSON(&updatedService); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    // Logic to update the service goes here
    c.JSON(http.StatusOK, updatedService)
}

// DeleteService deletes a service by ID
func DeleteService(c *gin.Context) {
    id := c.Param("id")
    // Logic to delete the service goes here
    c.JSON(http.StatusNoContent, nil)
}