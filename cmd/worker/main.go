package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"strings"
	"time"

	"example.com/pz9-cache/internal/data"
	"example.com/pz9-cache/internal/rabbitmq"
	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	dbFile := "guestbook.db"

	// 1. Initialize SQLite Database Repo
	log.Printf("Worker connecting to SQLite database: %s...", dbFile)
	repo, err := data.NewRepo(dbFile)
	if err != nil {
		log.Fatalf("Worker failed to initialize SQLite repo: %v", err)
	}
	defer repo.Close()

	// 2. Connect to RabbitMQ
	rabbitmqURL := os.Getenv("RABBITMQ_URL")
	if rabbitmqURL == "" {
		rabbitmqURL = "amqp://guest:guest@localhost:5672/"
	}
	log.Printf("Worker connecting to RabbitMQ at %s...", rabbitmqURL)
	conn, ch, err := rabbitmq.Connect(rabbitmqURL)
	if err != nil {
		log.Fatalf("Worker failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()
	defer ch.Close()

	// 3. Configure Dead Letter Exchange (DLX) & Dead Letter Queue (DLQ)
	err = ch.ExchangeDeclare(
		"tasks_dlx", // name
		"direct",    // type
		true,        // durable
		false,       // auto-deleted
		false,       // internal
		false,       // no-wait
		nil,         // arguments
	)
	if err != nil {
		log.Fatalf("Worker failed to declare DLX: %v", err)
	}

	_, err = ch.QueueDeclare(
		"tasks_dlq", // name
		true,        // durable
		false,       // delete when unused
		false,       // exclusive
		false,       // no-wait
		nil,         // arguments
	)
	if err != nil {
		log.Fatalf("Worker failed to declare DLQ: %v", err)
	}

	err = ch.QueueBind(
		"tasks_dlq", // queue name
		"tasks_dlq", // routing key
		"tasks_dlx", // exchange
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Worker failed to bind DLQ to DLX: %v", err)
	}

	// Declare main queue with DLX arguments
	queueName := "tasks"
	args := amqp.Table{
		"x-dead-letter-exchange":    "tasks_dlx",
		"x-dead-letter-routing-key": "tasks_dlq",
	}
	_, err = ch.QueueDeclare(
		queueName, // name
		true,      // durable
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		args,      // arguments linking to DLX
	)
	if err != nil {
		log.Fatalf("Worker failed to declare tasks queue: %v", err)
	}

	// 4. Set Qos (prefetch count = 1)
	err = ch.Qos(
		1,     // prefetch count
		0,     // prefetch size
		false, // global
	)
	if err != nil {
		log.Fatalf("Worker failed to set Qos: %v", err)
	}
	log.Println("Worker Qos prefetch set to 1.")

	// 5. Start consuming
	msgs, err := ch.Consume(
		queueName, // queue
		"",        // consumer tag
		false,     // auto-ack (set to false for manual ack)
		false,     // exclusive
		false,     // no-local
		false,     // no-wait
		nil,       // args
	)
	if err != nil {
		log.Fatalf("Worker failed to register consumer: %v", err)
	}

	log.Println("Worker successfully started. Waiting for tasks...")

	// 6. Message Processing Loop
	forever := make(chan bool)

	go func() {
		for d := range msgs {
			log.Printf("[Worker] Message received: %s", d.Body)

			var task data.Task
			if err := json.Unmarshal(d.Body, &task); err != nil {
				log.Printf("[Worker] Error: Failed to parse task: %v. Rejecting message.", err)
				d.Nack(false, false) // reject message, do not requeue -> routes to DLQ
				continue
			}

			// A. Idempotency Check
			currentTask, err := repo.GetTaskByID(task.ID)
			if err == nil && currentTask.Status == "completed" {
				log.Printf("[Worker] Task ID=%d is already COMPLETED. Skipping processing (Idempotency check passed).", task.ID)
				d.Ack(false)
				continue
			}

			log.Printf("[Worker] Processing Task: ID=%d, Title=%q, Status=%q", task.ID, task.Title, task.Status)

			// Update status to 'in_progress'
			_, _ = repo.UpdateTask(task.ID, "in_progress")

			// Simulate work delay
			time.Sleep(2 * time.Second)

			// B. Simulated Processing Error Check (title contains 'fail' or 'ошибка')
			titleLower := strings.ToLower(task.Title)
			if strings.Contains(titleLower, "ошибка") || strings.Contains(titleLower, "fail") {
				retryCount := int32(0)
				if rawVal, ok := d.Headers["x-retry-count"]; ok {
					if val, ok := rawVal.(int32); ok {
						retryCount = val
					} else if val, ok := rawVal.(int64); ok {
						retryCount = int32(val)
					}
				}

				log.Printf("[Worker] Simulated error triggered for Task ID=%d. Current retry count: %d", task.ID, retryCount)

				if retryCount < 3 {
					newRetryCount := retryCount + 1
					log.Printf("[Worker] Task ID=%d failed. Retry %d/3. Re-publishing with delay...", task.ID, newRetryCount)

					time.Sleep(1 * time.Second)

					// Re-publish task to tasks queue with incremented header
					ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					err = ch.PublishWithContext(ctx,
						"",        // exchange
						queueName, // routing key
						false,     // mandatory
						false,     // immediate
						amqp.Publishing{
							ContentType:  "application/json",
							DeliveryMode: amqp.Persistent,
							Headers: amqp.Table{
								"x-retry-count": newRetryCount,
							},
							Body:         d.Body,
						},
					)
					cancel()

					if err != nil {
						log.Printf("[Worker] Error: Failed to re-publish task: %v. Requeuing original message.", err)
						d.Nack(false, true) // requeue to try again later
					} else {
						d.Ack(false)
						log.Printf("[Worker] Task ID=%d successfully re-published. Original message acknowledged.", task.ID)
					}
				} else {
					log.Printf("[Worker] Task ID=%d failed after %d retries. Routing to DLQ...", task.ID, retryCount)
					
					// Update status to 'failed' in SQLite so UI knows it failed
					_, dbErr := repo.UpdateTask(task.ID, "failed")
					if dbErr != nil {
						log.Printf("[Worker] Error: Failed to mark task as failed in DB: %v", dbErr)
					}

					d.Nack(false, false) // reject, requeue: false -> routes to DLQ
					log.Printf("[Worker] Task ID=%d NACKed (requeue=false). Routed to DLQ.", task.ID)
				}
				continue
			}

			// C. Successful Processing
			updatedTask, err := repo.UpdateTask(task.ID, "completed")
			if err != nil {
				log.Printf("[Worker] Error: Failed to update task status to completed in DB: %v", err)
			} else {
				log.Printf("[Worker] Database updated: Task ID=%d status is now %q", updatedTask.ID, updatedTask.Status)
			}

			// Acknowledge the message
			err = d.Ack(false)
			if err != nil {
				log.Printf("[Worker] Error: Failed to send ACK: %v", err)
			} else {
				log.Printf("[Worker] Task ID=%d successfully processed and ACK sent.", task.ID)
			}
		}
	}()

	<-forever
}
