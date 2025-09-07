Distributed Order Processing System (Synchronous Version)
This is a robust, synchronous implementation of an order processing system built with Go, the Fiber web framework, and GORM with a PostgreSQL database. It demonstrates best practices for building reliable APIs, including transactional integrity, idempotency, and race condition prevention.

✨ Features		
Order Creation: Create orders with multiple products.

Stock Management: Atomically reserves stock on order creation and deducts it upon successful payment.

Payment Processing: Handles multiple payment attempts, with a "three-strikes" rule that automatically cancels an order after three failed payments.

Idempotency: Prevents duplicate order creation and payment processing using client-provided keys.

Transactional Integrity: All database operations are wrapped in transactions to ensure data consistency.

Race Condition Prevention: Uses database-level locking (SELECT FOR UPDATE) to prevent overselling and duplicate payment processing under high concurrency.

🚀 How to Run
Prerequisites
Go (version 1.18 or higher)

PostgreSQL (running locally or accessible)

1. Set up the Database (DB)
First, connect to your local PostgreSQL instance and create a new database for the project.

CREATE DATABASE order_system;

2. Install Dependencies
Navigate to the project directory in your terminal and install the required Go modules.

go mod tidy

3. Run the API
You can now run the application. The server will connect to the database, automatically create all the necessary tables (AutoMigrate), and seed it with initial product and customer data.

go run main.go

The API server will start and be accessible at http://localhost:3000.

🛠️ Example API Requests (cURL/Postman)
Here are some examples of how to use the API with curl.

1. Create a New Order
The idempotency_key is optional for easy testing. If you omit it, the server generates a unique one. For retrying a request, you must send the same key.

curl -X POST http://localhost:3000/orders \
-H "Content-Type: application/json" \
-d '{
    "customer_id": 1,
    "items": [
        {"product_id": 1, "quantity": 1},
        {"product_id": 2, "quantity": 2}
    ],
    "idempotency_key": "a1b2c3d4-e5f6-7890-1234-567890abcdef"
}'

2. Confirm a Successful Payment
Replace <YOUR_ORDER_ID> with the order_id from the previous step.

The transaction_reference must be unique for each new payment attempt.

curl -X POST http://localhost:3000/orders/<YOUR_ORDER_ID>/payment \
-H "Content-Type: application/json" \
-d '{
    "transaction_reference": "txn_success_12345",
    "status": "SUCCESS"
}'


3. Submit a Failed Payment
After 3 failed payment attempts (each with a unique transaction_reference), the order will be automatically cancelled.

curl -X POST http://localhost:3000/orders/<YOUR_ORDER_ID>/payment \
-H "Content-Type: application/json" \
-d '{
    "transaction_reference": "txn_failed_67890",
    "status": "FAILED"
}'

4. Get Order Details
This endpoint shows the complete state of an order, including its items, customer details, and all associated payment attempts.

curl -X GET http://localhost:3000/orders/<YOUR_ORDER_ID>

⚙️ System Behavior Description
This system operates synchronously. There are no background consumers or message queues. All logic is handled directly within the API request-response cycle.

Order Lifecycle
Creation: An order is created with the status PENDING_PAYMENT. Stock for the items is reserved but not yet deducted from the main inventory.

Payment: The client can make multiple payment attempts.

On Success: If a payment is successful, the order status is updated to READY_FOR_DISPATCH. The reserved stock is permanently deducted from the main stock count. No further payments are allowed.

On Failure: If a payment fails, the attempt is recorded. The order remains in PENDING_PAYMENT status.

Cancellation (Three-Strikes Rule): If an order accumulates three failed payment attempts, the system automatically transitions the order status to FAILED. At this point, the reserved stock is released back into the available pool, and no further payments are allowed.

Idempotency
Order Creation: If an order is created with an idempotency_key that has been used before, the system will not create a new order. Instead, it will return a 409 Conflict status and the details of the original order.

Payment Confirmation: The transaction_reference acts as the idempotency key for payments. If a payment is submitted with a reference that has already been processed, the system returns the details of the original payment transaction without re-processing it.
