package handlers
import(
	"order-system/internal/models"
	"order-system/internal/db"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"log"
)

type PaymentRequest struct {
	TransactionReference  string `json:"transaction_reference"`
	Status    string `json:"status"` // SUCCESS or FAILED
}

func ConfirmPayment(c *fiber.Ctx) error {
	orderID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Order ID"})
	}
	paymentreq := new(PaymentRequest)
	if err:=c.BodyParser(&paymentreq); err!=nil{
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message":"Invalid body request"})
	}

	if paymentreq.TransactionReference == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Transaction reference is required"})
	}

	tx := db.DB.Begin()
	// Idempotency Check: See if a payment with this reference already exists.
	var existingPayment models.Payment
	if err := tx.Where("transaction_reference = ?", paymentreq.TransactionReference).First(&existingPayment).Error; err == nil {
		tx.Rollback()
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "This payment has already been processed.",
			"payment": existingPayment,
		})
	}

	var order models.Order
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Items").Where("ID=?", orderID).First(&order).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Order not found", "ID":orderID})
	}
	if order.Status!=models.StatusPendingPayment{
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Order is not awaiting payment","current_status": order.Status,})
	}
	// Create the new payment record
	newPayment := models.Payment{
		OrderID:              order.ID,
		TransactionReference: paymentreq.TransactionReference,
		Amount:               order.TotalPrice,
	}
	
	var newOrderStatus models.OrderStatus = order.Status // Default to not changing status

	if paymentreq.Status=="SUCCESS" {
		newPayment.Status = models.PaymentStatusSuccess
		newOrderStatus = models.StatusReadyForDispatch
		for _, item := range order.Items {
			if err := tx.Model(&models.Product{}).Where("ID = ?", item.ProductID).Updates(map[string]interface{}{
				"stock":    gorm.Expr("stock - ?", item.Quantity),
				"reserved": gorm.Expr("reserved - ?", item.Quantity),
			}).Error; err != nil {
				tx.Rollback()
				log.Printf("CRITICAL: Failed to deduct stock for product %d on confirmed order %s", item.ProductID, order.ID)
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to deduct stock"})
			}
		}
	} else if paymentreq.Status=="FAILED"{
		newPayment.Status = models.PaymentStatusFailed

		// Count existing failed payments for this order
		var failedCount int64
		if err := tx.Model(&models.Payment{}).Where("order_id = ? AND status = ?", order.ID, models.PaymentStatusFailed).Count(&failedCount).Error; err != nil {
			tx.Rollback()
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not count failed payments"})
		}
		
		// The count includes the current attempt which we haven't saved yet, so we check against 2 (for the 3rd attempt)
		if failedCount >= 2 {
			newOrderStatus = models.StatusFailed
			log.Printf("Order %s has failed payment 3 times. Cancelling order and releasing stock.", order.ID)
			
			// Release reserved stock
			for _, item := range order.Items {
				if err := tx.Model(&models.Product{}).Where("id = ?", item.ProductID).Update("reserved", gorm.Expr("reserved - ?", item.Quantity)).Error; err != nil {
					tx.Rollback()
					log.Printf("CRITICAL: Failed to release stock for product %d on failed order %s", item.ProductID, order.ID)
					return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to release reserved stock"})
				}
			}
		}

	} else{
		tx.Rollback()
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid payment status"})
	}
	
	// Save the new payment record
	if err := tx.Create(&newPayment).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to record payment"})
	}

	// If the status has changed, update the order.
	if newOrderStatus != order.Status {
		if err := tx.Model(&order).Update("status", newOrderStatus).Error; err != nil {
			tx.Rollback()
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update order status"})
		}
	}

	if err := tx.Commit().Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to commit transaction"})
	}

    // Return the newly created payment object
	return c.Status(fiber.StatusCreated).JSON(newPayment)
}