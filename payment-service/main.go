package main

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {

	password := os.Getenv("RABBITMQ_PASSWORD")
	if password == "" {
		log.Fatal("Set RABBITMQ_PASSWORD before starting the consumer")
	}
	uri := url.URL{Scheme: "amqp", Host: "rabbitmq:5672", User: url.UserPassword("admin", password), Path: "/"}
	var conn *amqp.Connection
	var err error

	// Retry logic for RabbitMQ connection
	for i := 0; i < 10; i++ {
		conn, err = amqp.Dial(uri.String())
		if err == nil {
			break
		}

		log.Println("Waiting for RabbitMQ to start...")
		log.Println("Broker connection failed")
		time.Sleep(5 * time.Second)
	}

	if err != nil {
		log.Fatal("Failed to connect to RabbitMQ after retries:", err)
	}

	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal("Failed to open channel:", err)
	}
	defer ch.Close()

	q, err := ch.QueueDeclare(
		"orderQueue",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal("Failed to declare queue:", err)
	}

	msgs, err := ch.Consume(
		q.Name,
		"",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal("Failed to register consumer:", err)
	}

	fmt.Println("Payment service waiting for orders...")

	forever := make(chan bool)

	go func() {
		for d := range msgs {
			fmt.Println("Payment processing order:", string(d.Body))
		}
	}()

	<-forever
}
