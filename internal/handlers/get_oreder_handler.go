package handlers
import(
	"order-system/internal/models"
	"order-system/internal/db"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)



//retrives the current state of an order.
func GetOrder(c *fiber.Ctx) error {
	orderID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Order ID"})
	}

	var order models.Order
	if err := db.DB.Preload("Items.Product").Preload("Customer").First(&order, "id = ?", orderID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Order not found"})
	}

	return c.JSON(order)
}