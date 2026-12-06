package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/nats-io/nats.go/jetstream"
	"go.laravel.com/db"
)

func ensureConsumer(ctx context.Context, js jetstream.JetStream, c config) (jetstream.Consumer, error) {
	stream, err := js.Stream(ctx, c.stream)
	if err != nil {
		return nil, fmt.Errorf("failed to access stream `%s`: %w", c.stream, err)
	}
	// Like get_or_create_consumer, bind without updating an existing durable:
	// its filter, delivery policy and checkpoint belong to the stream operator.
	consumer, err := stream.Consumer(ctx, c.consumer)
	if errors.Is(err, jetstream.ErrConsumerNotFound) {
		consumer, err = stream.CreateConsumer(ctx, jetstream.ConsumerConfig{
			Durable: c.consumer, AckPolicy: jetstream.AckExplicitPolicy,
			DeliverPolicy: jetstream.DeliverNewPolicy, FilterSubject: c.filter,
		})
		if errors.Is(err, jetstream.ErrConsumerExists) {
			consumer, err = stream.Consumer(ctx, c.consumer)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("failed to ensure consumer `%s` on stream `%s`: %w", c.consumer, c.stream, err)
	}
	return consumer, nil
}

type eventHandler func(context.Context, config, jetstream.Msg) error

func process(ctx context.Context, conn *db.DB, c config, log logger, handle eventHandler, msg jetstream.Msg) {
	err := handle(conn.Context(ctx), c, msg)
	if err == nil {
		err = msg.Ack()
	}
	if err != nil {
		log.processFailed(c, msg, err)
		_ = msg.Nak()
	}
}

func consume(ctx context.Context, conn *db.DB, c config, consumer jetstream.Consumer, log logger, handle eventHandler) error {
	log.info("nats.consumer.listening", c.fields())
	messages, err := consumer.Messages()
	if err != nil {
		return fmt.Errorf("failed to start message consumer: %w", err)
	}
	defer messages.Stop()
	// A signal interrupts an idle pull, but a message already handed to a
	// handler must finish processing and ACKing before the connection drains.
	work := context.WithoutCancel(ctx)
	for ctx.Err() == nil {
		msg, err := messages.Next(jetstream.NextContext(ctx))
		if err != nil {
			if ctx.Err() != nil || (errors.Is(err, jetstream.ErrMsgIteratorClosed) && !errors.Is(err, jetstream.ErrConnectionClosed)) {
				return nil
			}
			return fmt.Errorf("failed while reading messages: %w", err)
		}
		process(work, conn, c, log, handle, msg)
	}
	return nil
}
