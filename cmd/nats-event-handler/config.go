package main

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

type config struct {
	kind, url, stream, filter, consumer string
	token, user, pass, creds            string
}

func loadConfig(getenv func(string) string) (config, error) {
	get := func(key string) string { return strings.TrimSpace(getenv(key)) }
	c := config{
		kind: get("KIND"), url: get("NATS_URL"),
		token: get("NATS_TOKEN"), user: get("NATS_USER"),
		pass: get("NATS_PASS"), creds: get("NATS_CREDS"),
	}
	switch c.kind {
	case "ALERTS_EVENT":
		c.stream, c.filter, c.consumer = "KEYCLOAK_ALERTS_EVENTS", "keycloak.alerts.event.>", "domus-nats-event-handler-alerts-event"
	case "ALERTS_ADMIN":
		c.stream, c.filter, c.consumer = "KEYCLOAK_ALERTS_ADMIN_EVENTS", "keycloak.alerts.admin-event.>", "domus-nats-event-handler-alerts-admin"
	case "":
		return config{}, errors.New("KIND is required (ALERTS_EVENT or ALERTS_ADMIN)")
	default:
		return config{}, fmt.Errorf("KIND must be ALERTS_EVENT or ALERTS_ADMIN, got `%s`", c.kind)
	}
	if (c.user == "") != (c.pass == "") {
		return config{}, errors.New("NATS_USER and NATS_PASS must be set together")
	}
	methods := 0
	for _, v := range []string{c.token, c.user, c.creds} {
		if v != "" {
			methods++
		}
	}
	if methods > 1 {
		return config{}, errors.New("Only one NATS authentication method may be set (NATS_TOKEN, NATS_USER/NATS_PASS, or NATS_CREDS)")
	}
	if c.url == "" {
		c.url = "nats://127.0.0.1:4222"
	}
	if override := get("NATS_STREAM"); override != "" {
		c.stream = override
	}
	if override := get("NATS_FILTER"); override != "" {
		c.filter = override
	}
	if override := get("NATS_CONSUMER"); override != "" {
		c.consumer = override
	}
	return c, nil
}

func (c config) fields() map[string]any {
	return map[string]any{"kind": c.kind, "stream": c.stream, "filter": c.filter, "consumer": c.consumer}
}

// Keep URL-embedded credentials (including tokens in the username slot) out of logs.
func logURL(raw string) string {
	if !strings.Contains(raw, "@") {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || strings.Contains(raw, ",") {
		return "[redacted]"
	}
	u.User = nil
	return u.String()
}
