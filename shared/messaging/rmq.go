package messaging

import (
	"context"
	"encoding/json"
	"errors"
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

type Message struct {
	Target   MessageTarget      `json:"target"`
	Type     contracts.Contract `json:"type"`
	Data     json.RawMessage    `json:"data"`
	SenderId string             `json:"sender_id"`
}

type MessageTarget struct {
	Type string   `json:"type"`
	Ids  []string `json:"ids"`
}

func (q RabbitMq) PublishWithContext(ctx context.Context, exchange string, routingKey contracts.Contract, msg Message) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	return q.ch.PublishWithContext(ctx,
		exchange,           // exchange
		string(routingKey), // routing key
		false,              // mandatory
		false,              // immediate
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         body,
		})
}

func (q RabbitMq) ConsumeMessages(ctx context.Context, queue string) (chan Message, error) {
	msgs, err := q.ch.ConsumeWithContext(ctx,
		queue, // queue
		"",    // consumer
		true,  // auto-ack
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,   // args
	)

	if err != nil {
		return nil, err
	}

	msgChan := make(chan Message, 100)

	go func() {
		for msg := range msgs {
			var m Message

			if err := json.Unmarshal(msg.Body, &m); err != nil {
				continue
			}

			msgChan <- m
		}

		close(msgChan)
	}()

	return msgChan, nil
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
	SetYtVideoQueue                = "set_yt_video_queue"
	ChangeYtVideoStateQueue        = "change_yt_video_state_queue"
	NotifyYtVideoSetQueue          = "notify_yt_video_set_queue"
	NotifyYtVideoStateChangedQueue = "notify_yt_video_state_changed_queue"
	NotifyViewerJoinedQueue        = "notify_viewer_joined_queue"
	SendQueryQueue                 = "send_query_queue"
)

func (rmq RabbitMq) declareExchangesAndQueues() error {
	errs := []error{}

	errs = append(errs, rmq.ch.ExchangeDeclare(
		RoomExchange, // name
		"topic",      // type
		true,         // durability
		false,        // auto-deleted
		false,        // internal
		false,        // no-wait
		nil,          // arguments
	))

	errs = append(errs, rmq.declareAndBindQueue(
		NotifyViewerJoinedQueue,
		RoomExchange,
		[]contracts.Contract{contracts.RoomEventUsersUpdated},
	))

	errs = append(errs, rmq.declareAndBindQueue(
		SetYtVideoQueue,
		RoomExchange,
		[]contracts.Contract{contracts.RoomCmdSetYtVideo},
	))

	errs = append(errs, rmq.declareAndBindQueue(
		NotifyYtVideoSetQueue,
		RoomExchange,
		[]contracts.Contract{contracts.RoomEventYtVideoSet},
	))

	errs = append(errs, rmq.declareAndBindQueue(
		ChangeYtVideoStateQueue,
		RoomExchange,
		[]contracts.Contract{
			contracts.RoomCmdPlayYtVideo,
			contracts.RoomCmdPauseYtVideo,
			contracts.RoomCmdSeekYtVideo,
			contracts.RoomStateYtVideoProgress,
		},
	))

	errs = append(errs, rmq.declareAndBindQueue(
		NotifyYtVideoStateChangedQueue,
		RoomExchange,
		[]contracts.Contract{
			contracts.RoomEventYtVideoPlayed,
			contracts.RoomEventYtVideoPaused,
			contracts.RoomEventYtVideoSeeked,
			contracts.RoomEventYtVideoProgressUpdated,
		},
	))

	errs = append(errs, rmq.declareAndBindQueue(
		SendQueryQueue,
		RoomExchange,
		[]contracts.Contract{
			contracts.RoomQueryYtVideoProgress,
		},
	))

	return errors.Join(errs...)
}

func (rmq RabbitMq) declareAndBindQueue(queue, exchange string, routingKeys []contracts.Contract) error {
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
			queue,       // name
			string(key), // key
			exchange,    // exchange
			false,       // no-wait
			nil,         // arguments
		)

		if err != nil {
			return fmt.Errorf("failed to bind queue '%v' to exchange '%v': %w", queue, exchange, err)
		}
	}

	return nil
}
