package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"go.laravel.com/db"

	"app/models"
)

func TestEventEnrichment(t *testing.T) {
	for _, tt := range []struct {
		name, kind, body, lookup string
	}{
		{"known user", "ALERTS_EVENT", `{"userId":"subject","big":9007199254740993}`, "subject"},
		{"admin actor rather than target", "ALERTS_ADMIN", `{"authDetails":{"userId":"subject"},"userId":"target"}`, "subject"},
		{"unknown user", "ALERTS_EVENT", `{"userId":"absent"}`, "absent"},
		{"unavailable DB", "ALERTS_ADMIN", `{"authDetails":{"userId":"db-down"}}`, "db-down"},
		{"invalid JSON stays raw", "ALERTS_EVENT", "{\"userId\":\"bogus\"} trailing\n", ""},
		{"array", "ALERTS_EVENT", `[1,{"userId":"not-an-actor"}]`, ""},
		{"null", "ALERTS_ADMIN", "null", ""},
		{"string", "ALERTS_EVENT", `"raw string"`, ""},
		{"no user", "ALERTS_EVENT", `{"userId":null}`, ""},
		{"malformed ID", "ALERTS_ADMIN", `{"authDetails":"bogus"}`, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out, diag bytes.Buffer
			msg := &testMsg{
				body:    tt.body,
				headers: nats.Header{"Tag": {"a", "b"}},
				meta: &jetstream.MsgMetadata{
					Sequence: jetstream.SequencePair{Consumer: 10, Stream: 40}, NumDelivered: 2,
				},
			}
			type contextKey struct{}
			ctx := context.WithValue(t.Context(), contextKey{}, true)
			var seen []string
			err := (logger{&out, &diag}).writeEvent(ctx, config{kind: tt.kind, stream: "S"}, msg,
				func(ctx context.Context, id string) (*models.User, error) {
					if ctx.Value(contextKey{}) != true {
						t.Error("worker lost contextual application services")
					}
					if _, ok := ctx.Deadline(); !ok {
						t.Error("lookup is not bounded")
					}
					seen = append(seen, id)
					switch id {
					case "subject":
						return &models.User{ID: 7, Email: "must-not-appear", Password: new("must-not-appear")}, nil
					case "db-down":
						return nil, errors.New("must-not-appear")
					}
					return nil, nil
				})
			if err != nil || strings.Join(seen, ",") != tt.lookup || len(seen) > 1 {
				t.Fatalf("lookups=%v, err=%v", seen, err)
			}
			var rec struct {
				Level, Msg, Kind, Stream, Subject string
				Seq                               int
				Redelivered                       bool
				Headers                           map[string]string
				Event                             json.RawMessage
				LocalID                           *int64 `json:"local_user_id"`
			}
			if err := json.Unmarshal(out.Bytes(), &rec); err != nil {
				t.Fatal(err)
			}
			if rec.Level != "info" || rec.Msg != "nats.event" || rec.Kind != tt.kind || rec.Stream != "S" ||
				rec.Subject != msg.Subject() || rec.Seq != 40 || !rec.Redelivered || rec.Headers["Tag"] != "a,b" {
				t.Fatalf("wrong metadata: %s", out.Bytes())
			}
			want := tt.body
			if !json.Valid([]byte(tt.body)) {
				b, _ := json.Marshal(tt.body)
				want = string(b)
			}
			decode := func(s string) any {
				t.Helper()
				var v any
				d := json.NewDecoder(strings.NewReader(s))
				d.UseNumber()
				if err := d.Decode(&v); err != nil {
					t.Fatal(err)
				}
				return v
			}
			if !reflect.DeepEqual(decode(want), decode(string(rec.Event))) {
				t.Fatalf("payload got %s, want %s", rec.Event, want)
			}
			if (rec.LocalID != nil) != (tt.lookup == "subject") || (rec.LocalID != nil && *rec.LocalID != 7) {
				t.Fatalf("unexpected enrichment: %s", out.Bytes())
			}
			if strings.Contains(out.String()+diag.String(), "must-not-appear") ||
				strings.Contains(diag.String(), "nats.event.user_lookup_failed") != (tt.lookup == "db-down") {
				t.Fatalf("unexpected private data/diagnostics: %s %s", out.Bytes(), diag.Bytes())
			}
		})
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestProcessingFailuresNak(t *testing.T) {
	for _, tt := range []struct {
		name    string
		out     io.Writer
		msg     testMsg
		wantAck []string
	}{
		{"failed output", brokenWriter{}, testMsg{
			meta: &jetstream.MsgMetadata{Sequence: jetstream.SequencePair{Stream: 1}},
		}, []string{"nak"}},
		{"failed ack", io.Discard, testMsg{
			meta:   &jetstream.MsgMetadata{Sequence: jetstream.SequencePair{Stream: 1}},
			ackErr: errors.New("ack failed"),
		}, []string{"ack", "nak"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var diag bytes.Buffer
			tt.msg.body = "not json"
			cfg, _ := fromEnv(map[string]string{"KIND": "ALERTS_EVENT"})
			log := logger{tt.out, &diag}
			handle := func(ctx context.Context, c config, m jetstream.Msg) error {
				return log.writeEvent(ctx, c, m, nil)
			}
			process(t.Context(), db.Unavailable(errors.New("unused")), cfg, log, handle, &tt.msg)
			if !reflect.DeepEqual(tt.msg.actions, tt.wantAck) ||
				!strings.Contains(diag.String(), `"msg":"nats.event.process_failed"`) ||
				!strings.Contains(diag.String(), `"body":"not json"`) {
				t.Fatalf("actions=%v diag=%s", tt.msg.actions, diag.Bytes())
			}
		})
	}
}
