package rmq

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mgiks/gether/shared/contracts"
	"github.com/mgiks/gether/shared/env"
	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMq struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

func (q RabbitMq) CloseConn() error {
	return q.conn.Close()
}

func (q RabbitMq) PublishWithContext(ctx context.Context, exchange, routingKey string, msg any) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	return q.ch.PublishWithContext(ctx,
		exchange,   // exchange
		routingKey, // routing key
		false,      // mandatory
		false,      // immediate
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         body,
		})
}

func NewRabbitMq() (RabbitMq, error) {
	url := env.GetString("RABBITMQ_URL", "amqp://guest:guest@rabbitmq:5672/")

	conn, err := amqp.Dial(url)
	if err != nil {
		return RabbitMq{}, err
	}

	ch, err := conn.Channel()
	if err != nil {
		return RabbitMq{}, err
	}

	rmq := RabbitMq{
		conn: conn,
		ch:   ch,
	}

	if err := rmq.declareExchangesAndQueues(); err != nil {
		rmq.CloseConn()
		return RabbitMq{}, fmt.Errorf("failed to declare exchanges and queues: %w", err)
	}

	return rmq, nil
}

const (
	RoomExchange = "room"
)

const (
	NotifyViewerJoinedQueue = "notify_viewer_joined_queue"
)

func (rmq RabbitMq) declareExchangesAndQueues() error {
	err := rmq.ch.ExchangeDeclare(
		RoomExchange, // name
		"topic",      // type
		true,         // durability
		false,        // auto-deleted
		false,        // internal
		false,        // no-wait
		nil,          // arguments
	)

	if err != nil {
		return fmt.Errorf("failed to declare exchange: %w", err)
	}

	err = rmq.declareAndBindQueue(
		NotifyViewerJoinedQueue,
		RoomExchange,
		[]string{
			string(contracts.RoomEventViewerJoined),
		},
	)

	if err != nil {
		return err
	}

	return nil
}

func (rmq RabbitMq) declareAndBindQueue(queue, exchange string, routingKeys []string) error {
	_, err := rmq.ch.QueueDeclare(
		queue, // name
		true,  // durability
		false, // auto-deleted
		false, // exclusive
		false, // no-wait
		nil,   // arguments
	)

	if err != nil {
		return fmt.Errorf("failed to declare queue '%v': %w", queue, err)
	}

	for _, key := range routingKeys {
		err := rmq.ch.QueueBind(
			queue,    // name
			key,      // key
			exchange, // exchange
			false,    // no-wait
			nil,      // arguments
		)

		if err != nil {
			return fmt.Errorf("failed to bind queue '%v' to exchange '%v': %w", queue, exchange, err)
		}
	}

	return nil
}
