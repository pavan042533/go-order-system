package handlers
import(
	"order-system/internal/models"
	"order-system/internal/db"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm/clause"
	"time"
)

type CreateOrderRequest struct{
	CustomerID uint `json:"customer_id"`
	Items      []struct {
		ProductID uint `json:"product_id"`
		Quantity       int       `json:"quantity"`
	} `json:"items"`
	IdempotencyKey string            `json:"idempotency_key"`
}

type CreateOrderResponse struct {
	OrderID    uuid.UUID   `json:"order_id"`
	Status     models.OrderStatus `json:"status"`
	TotalPrice float64     `json:"total_price"`
	CreatedAt  time.Time   `json:"created_at"`
    }

	
func CreateOrder(c *fiber.Ctx) error{
    var request CreateOrderRequest
	if err:= c.BodyParser(&request); err!=nil{
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Invalid request body"})
	}

	isIdempotencyKeyProvided := request.IdempotencyKey != ""
	if !isIdempotencyKeyProvided {
		request.IdempotencyKey = uuid.New().String()
	}

	// Checking Idempotency
	var existingOrder models.Order
	if err := db.DB.Where("idempotency_key = ?", request.IdempotencyKey).First(&existingOrder).Error; err == nil {
		// If an order is found, return the concise response format.
			response := CreateOrderResponse{
				OrderID:    existingOrder.ID,
				Status:     existingOrder.Status,
				TotalPrice: existingOrder.TotalPrice,
				CreatedAt:  existingOrder.CreatedAt,
			}
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"message": "Order with this idempotency key already exists", "order": response})
	}

	// transactional order creation
	tx := db.DB.Begin()
	if tx.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to start transaction"})
	}
	// Validate customer
	var customer models.Customer
	if err := tx.Where("ID = ?", request.CustomerID).First(&customer).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Customer not found"})
	}
	newOrder:= models.Order{
		ID: uuid.New(),
		CustomerID: customer.ID,
		Status: models.StatusPendingPayment,
	}
	var total float64=0
    // Validate produc and reserve stock
	for _,item:=range(request.Items){
		var product models.Product
		if err:=tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("ID = ?", item.ProductID).First(&product).Error; err!=nil{
			tx.Rollback()
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Product not found"})
		}
		if product.Stock-product.Reserved<item.Quantity{
			tx.Rollback()
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Product not found"})
		}
		product.Reserved+=item.Quantity
		if err := tx.Save(&product).Error; err != nil {
			tx.Rollback()
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to reserve stock"})
		}
		
		orderItem := models.OrderItem{
			OrderID:   newOrder.ID,
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			UnitPrice:     product.Price*float64(item.Quantity),
		}
		newOrder.Items = append(newOrder.Items, orderItem)
		total += product.Price * float64(item.Quantity)
	}
	newOrder.TotalPrice=total
	//Create the order
	if err := tx.Create(&newOrder).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create order"})
	}

	//Commit transaction 
	if err := tx.Commit().Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to commit transaction"})
	}

	createdOrderResponse := CreateOrderResponse{
		OrderID: newOrder.ID,
		Status: newOrder.Status,
		TotalPrice: newOrder.TotalPrice,
		CreatedAt: time.Now(),
	}
	return c.Status(fiber.StatusCreated).JSON(createdOrderResponse)
}