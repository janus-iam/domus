package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"app/database"
	"app/database/migrations"
	"app/models"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type testMsg struct {
	jetstream.Msg
	body    string
	headers nats.Header
	meta    *jetstream.MsgMetadata
	ackErr  error
	actions []string
}

func (m *testMsg) Subject() string      { return "keycloak.alerts.event.LOGIN" }
func (m *testMsg) Data() []byte         { return []byte(m.body) }
func (m *testMsg) Headers() nats.Header { return m.headers }
func (m *testMsg) Ack() error           { m.actions = append(m.actions, "ack"); return m.ackErr }
func (m *testMsg) Nak() error           { m.actions = append(m.actions, "nak"); return nil }
func (m *testMsg) Metadata() (*jetstream.MsgMetadata, error) {
	if m.meta == nil {
		return nil, errors.New("no metadata")
	}
	return m.meta, nil
}

func TestLogThenACKAndNAKOnFailure(t *testing.T) {
	cfg, _ := fromEnv(map[string]string{"KIND": "ALERTS_EVENT"})
	var out, errOut bytes.Buffer
	log := logger{&out, &errOut}
	msg := &testMsg{
		body:    `{"type":"LOGIN","id":18446744073709551615}`,
		headers: nats.Header{"X-Tag": {"one", "two"}},
		meta:    &jetstream.MsgMetadata{NumDelivered: 2, Sequence: jetstream.SequencePair{Stream: 42}},
		ackErr:  errors.New("ACK failed"),
	}
	handle := func(ctx context.Context, c config, m jetstream.Msg) error {
		msg.actions = append(msg.actions, "log")
		return log.logEvent(ctx, c, m)
	}
	process(t.Context(), db.Unavailable(errors.New("log-only")), cfg, log, handle, msg)
	if !reflect.DeepEqual(msg.actions, []string{"log", "ack", "nak"}) {
		t.Fatal(msg.actions)
	}
	checkJSON(t, out.Bytes(), `{"level":"info","msg":"nats.event","kind":"ALERTS_EVENT","stream":"KEYCLOAK_ALERTS_EVENTS","subject":"keycloak.alerts.event.LOGIN","seq":42,"redelivered":true,"headers":{"X-Tag":"one,two"},"event":{"type":"LOGIN","id":18446744073709551615}}`)
	checkJSON(t, errOut.Bytes(), `{"level":"error","msg":"nats.event.process_failed","kind":"ALERTS_EVENT","stream":"KEYCLOAK_ALERTS_EVENTS","subject":"keycloak.alerts.event.LOGIN","seq":42,"body":"{\"type\":\"LOGIN\",\"id\":18446744073709551615}","error":"ACK failed"}`)
}

func TestPayloadFallbacks(t *testing.T) {
	cfg, _ := fromEnv(map[string]string{"KIND": "ALERTS_ADMIN"})
	for _, tt := range []struct{ body, want string }{
		{"not JSON", `"not JSON"`}, {"null", "null"}, {"true", "true"}, {`"text"`, `"text"`},
		{"[]", "[]"}, {"two{}{}", `"two{}{}"`}, {"bad\xff\xff", `"bad��"`}, {"bad\xe2\x82", `"bad�"`},
		{`"\ud800"`, `"\"\\ud800\""`}, {"[1e999]", `"[1e999]"`}, {`{"a":1,"a":2}`, `{"a":2}`},
	} {
		var out bytes.Buffer
		log := logger{&out, &out}
		if err := log.logEvent(t.Context(), cfg, &testMsg{body: tt.body}); err != nil {
			t.Fatal(err)
		}
		checkJSON(t, out.Bytes(), `{"level":"info","msg":"nats.event","kind":"ALERTS_ADMIN","stream":"KEYCLOAK_ALERTS_ADMIN_EVENTS","subject":"keycloak.alerts.event.LOGIN","seq":null,"redelivered":false,"headers":{},"event":`+tt.want+`}`)
	}
}

func checkJSON(t *testing.T, got []byte, want string) {
	t.Helper()
	decode := func(data []byte) any {
		var result any
		d := json.NewDecoder(bytes.NewReader(data))
		d.UseNumber()
		if err := d.Decode(&result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	if !reflect.DeepEqual(decode(got), decode([]byte(want))) {
		t.Errorf("got %s; want %s", got, want)
	}
}

// Exercise the real handler boundary: the web/app pool writes a user, then
// a distinct worker pool on the same migrated file resolves it by Keycloak ID.
func TestHandlerQueriesSharedUserSchema(t *testing.T) {
	t.Setenv("DB_CONNECTION", "sqlite")
	t.Setenv("DATABASE_URL", "sqlite:"+t.TempDir()+"/app.sqlite")
	t.Setenv("DB_READ_HOSTS", "")
	t.Setenv("DB_WRITE_URL", "")
	conn, err := database.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := (db.Migrator{DB: conn, Migrations: migrations.All}).Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	id := "kc-user-id"
	user := models.User{Name: "Ada", Email: "ada@example.test", KeycloakID: &id}
	if err := model.Create(conn.Context(t.Context()), &user); err != nil {
		t.Fatal(err)
	}
	worker, err := database.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer worker.Close()
	cfg, _ := fromEnv(map[string]string{"KIND": "ALERTS_EVENT"})
	var out bytes.Buffer
	log := logger{&out, &out}
	handle := func(ctx context.Context, _ config, msg jetstream.Msg) error {
		u, err := model.Query[models.User]().Where("keycloak_id", "=", string(msg.Data())).First(ctx)
		if err != nil {
			return err
		}
		if u.ID != user.ID || u.Email != user.Email {
			return fmt.Errorf("queried different user: %d", u.ID)
		}
		return nil
	}
	for _, tt := range []struct{ id, action string }{{id, "ack"}, {"unknown-user", "nak"}} {
		msg := &testMsg{body: tt.id}
		process(t.Context(), worker, cfg, log, handle, msg)
		if !reflect.DeepEqual(msg.actions, []string{tt.action}) {
			t.Errorf("wanted %s for %s; got %v (%s)", tt.action, tt.id, msg.actions, &out)
		}
	}
}
