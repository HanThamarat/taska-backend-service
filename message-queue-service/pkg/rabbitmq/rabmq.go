package rabbitmq

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)


func RabbitMqCon() *amqp.Channel {

	user := os.Getenv("RABBITMQ_USER");
	pass := os.Getenv("RABBITMQ_PASS");
	host := os.Getenv("RABBITMQ_HOST");
	port := os.Getenv("RABBITMQ_PORT");

	dns := fmt.Sprintf("amqp://%s:%s@%s:%s/", user, pass, host, port);

	conn, err := amqp.Dial(dns);

	if err != nil {
		log.Fatal("RabbitMq Connection failed, please check your credential", err);
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %v", err);
	}

	fmt.Println("✅ RabbitMq Connected.");

	return ch;
}

func RabbitMqPub(topic string, body string) {
	ch := RabbitMqCon();

	q, err := ch.QueueDeclare(topic, true, false, false, false, nil);
	if err != nil {
		log.Fatalf("Failed to declare a queue: %v", err);
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second);
	defer cancel();

	err = ch.PublishWithContext(ctx,
		"",     // default exchange
		q.Name, // routing key (queue name)
		false,  // mandatory
		false,  // immediate
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "text/plain",
			Body:         []byte(body),
		},
	);

	if err != nil {
		log.Fatalf("Failed to publish: %v", err);
	}

	log.Printf("Sent: %s", body);
}

func RabbitMqSub(topic string) <- chan amqp.Delivery {
	ch := RabbitMqCon();

	q, err := ch.QueueDeclare(topic, true, false, false, false, nil);
	if err != nil {
		log.Fatalf("Failed to declare a queue: %v", err)
	}

	msgs, err := ch.Consume(
		q.Name, // queue
		"",     // consumer tag
		false,  // auto-ack (set false for manual ack)
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)

	if err != nil {
		log.Fatalf("Failed to register a consumer: %v", err)
	}

	return msgs;
}