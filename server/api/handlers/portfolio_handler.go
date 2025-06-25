package handlers

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "your_project_path/server/api/models"
)

// GetPortfolio handles GET requests to retrieve portfolio items
func GetPortfolio(c *gin.Context) {
    // Logic to retrieve portfolio items from the database
    var portfolios []models.Portfolio
    // Assuming a function GetAllPortfolios exists that fetches portfolios from the database
    if err := models.GetAllPortfolios(&portfolios); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to fetch portfolios"})
        return
    }
    c.JSON(http.StatusOK, portfolios)
}

// CreatePortfolio handles POST requests to create a new portfolio item
func CreatePortfolio(c *gin.Context) {
    var portfolio models.Portfolio
    if err := c.ShouldBindJSON(&portfolio); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
        return
    }
    // Assuming a function CreatePortfolio exists that saves the portfolio to the database
    if err := models.CreatePortfolio(&portfolio); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to create portfolio"})
        return
    }
    c.JSON(http.StatusCreated, portfolio)
}