package rabbitmq

import (
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Connect attempts to connect to RabbitMQ using the provided URL,
// retrying on failure to handle container startup latency.
func Connect(url string) (*amqp.Connection, *amqp.Channel, error) {
	var conn *amqp.Connection
	var err error

	for i := 0; i < 10; i++ {
		log.Printf("Connecting to RabbitMQ (attempt %d/10)...", i+1)
		conn, err = amqp.Dial(url)
		if err == nil {
			log.Println("Connected to RabbitMQ successfully.")
			break
		}
		log.Printf("Failed to connect to RabbitMQ: %v. Retrying in 2s...", err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		return nil, nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, nil, err
	}

	return conn, ch, nil
}
