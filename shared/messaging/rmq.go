package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/mgiks/gether/shared/contracts"
	"github.com/mgiks/gether/shared/env"
	amqp "github.com/rabbitmq/amqp091-go"
)

type rabbitMq struct {
	conn   *amqp.Connection
	ch     *amqp.Channel
	logger Logger
}

func (q rabbitMq) CloseConn() error {
	return q.conn.Close()
}

type Message struct {
	Targets  []string           `json:"target"`
	Type     contracts.Contract `json:"type"`
	Data     json.RawMessage    `json:"data"`
	SenderId string             `json:"sender_id"`
}

func (q rabbitMq) PublishToRoomExchangeWithContext(ctx context.Context, msg Message) error {
	return q.publishWithContext(ctx, RoomExchange, msg.Type, msg)
}

func (q rabbitMq) PublishToEmailExchangeWithContext(ctx context.Context, msg Message) error {
	return q.publishWithContext(ctx, EmailExchange, msg.Type, msg)
}

func (q rabbitMq) ConsumeMessages(ctx context.Context, queue string) (chan Message, error) {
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

type Logger interface {
	Debugw(msg string, keysAndVals ...any)
	Infow(msg string, keysAndVals ...any)
}

func NewRabbitMq(l Logger, retries int) (rabbitMq, error) {
	url := env.GetString("RABBITMQ_URL", "amqp://guest:guest@rabbitmq:5672/")

	conn, err := amqp.Dial(url)
	if err != nil {
		if retries < 1 {
			return rabbitMq{}, err
		}

		var (
			pow  float64 = 0
			base float64 = 2
		)

		for range retries {
			delay := time.Second * time.Duration(math.Pow(base, pow))

			l.Infow("retrying to connect...", "delay", fmt.Sprintf("%ds", int(delay.Seconds())))
			time.Sleep(delay)

			conn, err = amqp.Dial(url)
			if err != nil {
				pow += 1
				continue
			}

			break
		}

		if err != nil {
			return rabbitMq{}, err
		}
	}

	ch, err := conn.Channel()
	if err != nil {
		return rabbitMq{}, err
	}

	rmq := rabbitMq{
		conn:   conn,
		ch:     ch,
		logger: l,
	}

	if err := rmq.declareExchangesAndQueues(); err != nil {
		rmq.CloseConn()
		return rabbitMq{}, fmt.Errorf("failed to declare exchanges and queues: %w", err)
	}

	return rmq, nil
}

func (q rabbitMq) publishWithContext(ctx context.Context, exchange string, routingKey contracts.Contract, msg Message) error {
	q.logger.Debugw("published message", "exchange", exchange, "routingKey", routingKey, "msgType", msg.Type, "target", msg.Targets, "senderId", msg.SenderId)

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

const (
	RoomExchange  = "room"
	EmailExchange = "email"
)

const (
	ChangeUserStateQueue    = "change_user_state_queue"
	ChangeYtVideoStateQueue = "change_yt_video_state_queue"

	NotifyYtVideoStateChangedQueue = "notify_yt_video_state_changed_queue"
	NotifyUserStateChangedQueue    = "notify_user_state_changed_queue"
	NotifyMessageReceivedQueue     = "notify_message_received_queue"

	RequestQueue  = "request_queue"
	ResponseQueue = "response_queue"
)

const (
	SendEmailQueue = "send_email_queue"
)

func (rmq rabbitMq) declareExchangesAndQueues() error {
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

	errs = append(errs, rmq.ch.ExchangeDeclare(
		EmailExchange, // name
		"topic",       // type
		true,          // durability
		false,         // auto-deleted
		false,         // internal
		false,         // no-wait
		nil,           // arguments
	))

	errs = append(errs, rmq.declareAndBindQueue(
		ChangeUserStateQueue,
		RoomExchange,
		[]contracts.Contract{contracts.RoomEventUserDisconnected},
	))

	errs = append(errs, rmq.declareAndBindQueue(
		ChangeYtVideoStateQueue,
		RoomExchange,
		[]contracts.Contract{
			contracts.RoomCmdSetYtVideo,
			contracts.RoomCmdPlayYtVideo,
			contracts.RoomCmdPauseYtVideo,
			contracts.RoomCmdEndYtVideo,
			contracts.RoomCmdSeekYtVideo,
			contracts.RoomResponsePlayerState,
		},
	))

	errs = append(errs, rmq.declareAndBindQueue(
		NotifyUserStateChangedQueue,
		RoomExchange,
		[]contracts.Contract{contracts.RoomEventUsersUpdated},
	))

	errs = append(errs, rmq.declareAndBindQueue(
		NotifyYtVideoStateChangedQueue,
		RoomExchange,
		[]contracts.Contract{
			contracts.RoomEventYtVideoSet,
			contracts.RoomEventYtVideoPlayed,
			contracts.RoomEventYtVideoPaused,
			contracts.RoomEventYtVideoEnded,
			contracts.RoomEventYtVideoSeeked,
		},
	))

	errs = append(errs, rmq.declareAndBindQueue(
		NotifyMessageReceivedQueue,
		RoomExchange,
		[]contracts.Contract{contracts.RoomEventChatMessagesReceived},
	))

	errs = append(errs, rmq.declareAndBindQueue(
		RequestQueue,
		RoomExchange,
		[]contracts.Contract{
			contracts.RoomRequestPlayerState,
			contracts.RoomRequestPing,
		},
	))

	errs = append(errs, rmq.declareAndBindQueue(
		ResponseQueue,
		RoomExchange,
		[]contracts.Contract{
			contracts.RoomResponsePlayerState,
			contracts.RoomResponsePong,
		},
	))

	errs = append(errs, rmq.declareAndBindQueue(
		SendEmailQueue,
		EmailExchange,
		[]contracts.Contract{
			contracts.EmailCmdSendRegistrationCode,
		},
	))

	return errors.Join(errs...)
}

func (rmq rabbitMq) declareAndBindQueue(queue, exchange string, routingKeys []contracts.Contract) error {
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
