// Command nats-event-handler logs Keycloak alerts from a durable pull consumer.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"app/database"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/nats-io/nkeys"
	appconfig "go.laravel.com/config"
)

func main() {
	log := logger{out: os.Stdout, errOut: os.Stderr}
	if err := run(log); err != nil {
		log.fatal(err)
		os.Exit(1)
	}
}

func run(log logger) error {
	env := appconfig.ReadEnv(appconfig.Root())
	if err := env.Err(); err != nil {
		return err
	}
	c, err := loadConfig(func(key string) string { return env.String(key, "") })
	if err != nil {
		return err
	}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)
	go func() {
		select {
		case <-ctx.Done():
		case s := <-signals:
			if s == syscall.SIGTERM {
				cancel(errors.New("SIGTERM"))
			} else {
				cancel(errors.New("SIGINT"))
			}
		}
	}()

	closed := make(chan struct{})
	options := []nats.Option{
		nats.Name("domus-nats-event-handler-" + c.kind),
		nats.Timeout(5 * time.Second), nats.PingInterval(time.Minute), nats.MaxReconnects(-1),
		nats.ClosedHandler(func(*nats.Conn) { close(closed) }),
		nats.ErrorHandler(func(_ *nats.Conn, _ *nats.Subscription, err error) {
			_ = writeRecord(log.errOut, "error", "nats.client.error", map[string]any{"kind": c.kind, "error": err.Error()})
		}),
	}
	switch {
	case c.token != "":
		options = append(options, nats.Token(c.token))
	case c.user != "":
		options = append(options, nats.UserInfo(c.user, c.pass))
	case c.creds != "":
		data, err := os.ReadFile(c.creds)
		if err != nil {
			return fmt.Errorf("failed to load NATS credentials file: %w", err)
		}
		defer clear(data)
		// The Go parser also accepts a bare file as a JWT. Reject an
		// incomplete .creds file instead of sending its seed as a JWT.
		jwt, err := nkeys.ParseDecoratedJWT(data)
		if err != nil || strings.Count(jwt, ".") != 2 || strings.ContainsAny(jwt, "\r\n") {
			return errors.New("failed to load NATS credentials file: cannot parse user JWT")
		}
		key, err := nkeys.ParseDecoratedUserNKey(data)
		if err != nil {
			return fmt.Errorf("failed to load NATS credentials file: %w", err)
		}
		key.Wipe()
		options = append(options, nats.UserCredentialBytes(data))
	}

	conn, err := database.Open()
	if err != nil {
		return fmt.Errorf("failed to open application database: %w", err)
	}
	defer conn.Close()

	fields := c.fields()
	fields["url"] = logURL(c.url)
	log.info("nats.connecting", fields)
	nc, err := nats.Connect(c.url, options...)
	if err != nil {
		return fmt.Errorf("failed to connect to NATS: %w", err)
	}
	defer nc.Close()
	js, err := jetstream.New(nc)
	if err != nil {
		return err
	}
	consumer, err := ensureConsumer(ctx, js, c)
	if err == nil {
		log.info("nats.consumer.ready", c.fields())
		err = consume(ctx, conn, c, consumer, log, log.logEvent)
	}
	if ctx.Err() == nil {
		return err
	}
	log.info("nats.shutdown", map[string]any{"kind": c.kind, "signal": context.Cause(ctx).Error()})
	if err := nc.Drain(); err != nil {
		log.fatal(err)
	} else {
		<-closed // Drain starts asynchronously; keep process and SQL pool alive.
	}
	return nil
}
