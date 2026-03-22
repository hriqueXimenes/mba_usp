package msgbench

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/rabbitmq/amqp091-go"
)

// Client represents a RabbitMQ-based RPC client.
type Client struct {
	conn    *amqp091.Connection
	channel *amqp091.Channel
	queue   string
}

// NewClient creates a new client and establishes a connection to RabbitMQ.
func NewClient(amqpURL, queue string) (*Client, error) {
	conn, err := amqp091.Dial(amqpURL)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	return &Client{
		conn:    conn,
		channel: ch,
		queue:   queue,
	}, nil
}

// Call sends a request message and waits for a correlated response.
// This implements an RPC-style communication over RabbitMQ.
func (c *Client) Call(ctx context.Context) error {
	ch, err := c.conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	// Declare a temporary exclusive queue for receiving the response
	replyQueue, err := ch.QueueDeclare(
		"", // ✅ CORRETO (fila temporária)
		false,
		true,
		true,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	// Start consuming messages from the reply queue
	msgs, err := ch.Consume(
		replyQueue.Name,
		"",
		true, // auto-acknowledge messages
		true, // exclusive consumer
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	// Generate a unique correlation ID for this request
	corrID := uuid.NewString()

	// Publish the request message with correlation metadata
	err = ch.PublishWithContext(
		ctx,
		"",              // default exchange
		replyQueue.Name, // routing key (target queue)
		false,
		false,
		amqp091.Publishing{
			ContentType:   "text/plain",
			CorrelationId: corrID,
			ReplyTo:       replyQueue.Name,
			Body:          []byte("ping"),
		},
	)
	if err != nil {
		return err
	}

	// Wait for the response that matches the correlation ID
	for {
		select {
		case <-ctx.Done():
			fmt.Println("context done")
			return ctx.Err()

		case msg, ok := <-msgs:
			if !ok {
				return fmt.Errorf("reply consumer channel closed")
			}

			if msg.CorrelationId == corrID {
				return nil
			}
		}
	}
}
