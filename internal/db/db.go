package db

import (
	"order-system/internal/models"
	"log"
	"os"
	"fmt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	host:=os.Getenv("DB_HOST")
	dsn := fmt.Sprintf("host=%v user=%v password=%v dbname=%v port=%v sslmode=%v",host,os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"), os.Getenv("DB_PORT"), os.Getenv("DB_SSLMODE"))
	var err error
	DB, err = gorm.Open(postgres.New(postgres.Config{
    DSN:                  dsn,
    PreferSimpleProtocol: true, //  disables prepared statement caching
    }), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	DB.AutoMigrate(&models.Product{}, &models.Customer{}, &models.Order{}, &models.OrderItem{}, &models.Payment{})
	seedDatabase()
}


func seedDatabase() {
	// Check if data already exists to prevent re-seeding
	var customerCount int64
	DB.Model(&models.Customer{}).Count(&customerCount)
	if customerCount == 0 {
		log.Println("No customers found, seeding database...")
		customers := []models.Customer{
			{Name: "Alice", Email: "alice@example.com"},
			{Name: "Bob", Email: "bob@example.com"},
		}
		if err := DB.Create(&customers).Error; err != nil {
			log.Fatalf("Failed to seed customers: %v", err)
		}
	}

	var productCount int64
	DB.Model(&models.Product{}).Count(&productCount)
	if productCount == 0 {
		log.Println("No products found, seeding database...")
		products := []models.Product{
			{Name: "Laptop", Price: 1200.00, Stock: 50, Reserved: 0},
			{Name: "Mouse", Price: 25.00, Stock: 200, Reserved: 0},
			{Name: "Keyboard", Price: 75.50, Stock: 150, Reserved: 0},
		}
		if err := DB.Save(&products).Error; err != nil {
			log.Fatalf("Failed to seed products: %v", err)
		}
		log.Println("Database seeded successfully.")
	} else {
		log.Println("Database already contains data. Skipping seed.")
	}
}

