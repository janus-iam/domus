package main

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"golang.org/x/text/encoding/unicode"

	"app/models"
)

type logger struct {
	out, errOut io.Writer
}

type lookupUser func(context.Context, string) (*models.User, error)

func writeRecord(w io.Writer, level, msg string, fields map[string]any) error {
	fields["level"], fields["msg"] = level, msg
	return json.NewEncoder(w).Encode(fields)
}

func (l logger) info(msg string, fields map[string]any) {
	_ = writeRecord(l.out, "info", msg, fields)
}

func (l logger) fatal(err error) {
	_ = writeRecord(l.errOut, "error", "nats.fatal", map[string]any{"error": err.Error()})
}

func textBody(msg jetstream.Msg) string {
	// Match Rust's from_utf8_lossy, including malformed multi-byte sequences.
	b, _ := unicode.UTF8.NewDecoder().Bytes(msg.Data())
	return string(b)
}

// serde_json keeps signed/unsigned 64-bit integers exact and otherwise
// accepts finite doubles. Go's default "any" decoder rounds all numbers to
// float64 (including large integer IDs).
var eventNumbers = jsonv2.WithUnmarshalers(jsonv2.UnmarshalFromFunc(func(d *jsontext.Decoder, out *any) error {
	if d.PeekKind() != '0' {
		return errors.ErrUnsupported
	}
	raw, err := d.ReadValue()
	if err != nil {
		return err
	}
	n := json.Number(raw)
	if i, err := n.Int64(); err == nil {
		*out = i
	} else if u, err := strconv.ParseUint(n.String(), 10, 64); err == nil {
		*out = u
	} else {
		f, err := n.Float64()
		if err != nil {
			return err
		}
		*out = f
	}
	return nil
}))

func parseBody(body string) any {
	var value any
	if err := jsonv2.Unmarshal([]byte(body), &value, eventNumbers, jsontext.AllowDuplicateNames(true)); err != nil {
		return body
	}
	return value
}

// KETE user events identify the user directly; admin events identify the
// acting admin in authDetails, not the user/resource being administered.
func keycloakSubject(kind string, event any) string {
	obj, _ := event.(map[string]any)
	if kind == "ALERTS_ADMIN" {
		obj, _ = obj["authDetails"].(map[string]any)
	}
	id, _ := obj["userId"].(string)
	return id
}

func messageFields(c config, msg jetstream.Msg) (map[string]any, bool) {
	fields := map[string]any{"kind": c.kind, "stream": c.stream, "subject": msg.Subject(), "seq": nil}
	meta, err := msg.Metadata()
	if err != nil {
		return fields, false
	}
	fields["seq"] = meta.Sequence.Stream
	return fields, meta.NumDelivered > 1
}

// The default handler intentionally only logs. Additional handlers receive the
// same application SQL pool without opening a second connection or schema.
func (l logger) logEvent(ctx context.Context, c config, msg jetstream.Msg) error {
	return l.writeEvent(ctx, c, msg, models.UserByKeycloakID)
}

func (l logger) writeEvent(ctx context.Context, c config, msg jetstream.Msg, lookup lookupUser) error {
	fields, redelivered := messageFields(c, msg)
	headers := make(map[string]string, len(msg.Headers()))
	for k, values := range msg.Headers() {
		headers[k] = strings.Join(values, ",")
	}
	event := parseBody(textBody(msg))
	fields["event"] = event
	fields["headers"], fields["redelivered"] = headers, redelivered
	if id := keycloakSubject(c.kind, event); id != "" && lookup != nil {
		// Enrichment is optional. A slow or unavailable application DB must
		// not suppress the original log or force a redelivery.
		queryCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		user, lookupErr := lookup(queryCtx, id)
		cancel()
		if lookupErr != nil {
			_ = writeRecord(l.errOut, "warn", "nats.event.user_lookup_failed", map[string]any{
				"kind": c.kind, "stream": c.stream, "subject": msg.Subject(), "seq": fields["seq"],
			})
		} else if user != nil {
			fields["local_user_id"] = user.ID
		}
	}
	return writeRecord(l.out, "info", "nats.event", fields)
}

func (l logger) processFailed(c config, msg jetstream.Msg, err error) {
	fields, _ := messageFields(c, msg)
	fields["body"], fields["error"] = textBody(msg), err.Error()
	_ = writeRecord(l.errOut, "error", "nats.event.process_failed", fields)
}
