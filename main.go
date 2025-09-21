package main

import (
	"fmt"
	"handson-avenue/model"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	db := gormSetup()

	// Create a Gin router with default middleware (logger and recovery)
	r := gin.Default()

	// Define a simple GET endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "ok",
		})
	})

	r.GET("/events/types", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"types": []model.TransactionType{model.TransactionTypePIX, model.TransactionTypeTED, model.TransactionTypeCAMBIO, model.TransactionTypeCARTAO, model.TransactionTypeACAO, model.TransactionTypeWire},
		})
	})

	r.POST("/events", func(c *gin.Context) {
		var event model.TransactionEvent
		if err := c.ShouldBindJSON(&event); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		Balance := model.Balance{UserID: event.UserID, AccountType: event.Account, Currency: event.Currency}
		// Get balance
		err := db.FirstOrCreate(&Balance, Balance).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if event.Direction == "CREDITO" {
			Balance.Balance += event.Amount
		} else if event.Direction == "DEBITO" {
			Balance.Balance -= event.Amount
		}

		err = db.Updates(&Balance).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		fmt.Printf("Balance: %v\n", Balance)
		err = db.Create(&event).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err})
			return
		}
	})

	r.GET("/transactions/:userID", func(c *gin.Context) {
		userID := c.Param("userID")
		var events []model.TransactionEvent
		err := db.Where("user_id = ?", userID).Find(&events).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, events)

	})

	r.GET("/statement/:userID/:accountType/:currencyType", func(c *gin.Context) {
		userID := c.Param("userID")
		accountType := c.Param("accountType")
		fmt.Println("accountType", accountType)
		currentType := c.Param("currencyType")
		startDate := c.Query("startDate")
		endDate := c.Query("endDate")
		events := []model.TransactionEvent{}
		parsedStartDate, _ := time.Parse(time.DateOnly, startDate)
		parsedEndDate, err := time.Parse(time.DateOnly, endDate)
		if err != nil {
			fmt.Println(err)
		}
		err = db.Where("user_id = ? AND currency = ? AND account = ? AND created_at >= ? AND created_at <= ?", userID, currentType, accountType, parsedStartDate, parsedEndDate).Find(&events).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, events)
	})

	r.Run()
}

func gormSetup() *gorm.DB {
	db, err := gorm.Open(postgres.Open("host=localhost user=postgres password=postgres dbname=postgres port=5432 sslmode=disable"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}
	db.AutoMigrate(&model.TransactionEvent{}, &model.Balance{})
	return db
}
