package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nats-io/nkeys"
)

func fromEnv(env map[string]string) (config, error) {
	return loadConfig(func(k string) string { return env[k] })
}

func TestKindDefaults(t *testing.T) {
	for _, tt := range []struct{ kind, stream, filter, durable string }{
		{"ALERTS_EVENT", "KEYCLOAK_ALERTS_EVENTS", "keycloak.alerts.event.>", "domus-nats-event-handler-alerts-event"},
		{"ALERTS_ADMIN", "KEYCLOAK_ALERTS_ADMIN_EVENTS", "keycloak.alerts.admin-event.>", "domus-nats-event-handler-alerts-admin"},
	} {
		c, err := fromEnv(map[string]string{"KIND": " " + tt.kind + " ", "NATS_URL": "\t", "NATS_STREAM": " ", "NATS_FILTER": "", "NATS_CONSUMER": "  "})
		want := config{kind: tt.kind, url: "nats://127.0.0.1:4222", stream: tt.stream, filter: tt.filter, consumer: tt.durable}
		if err != nil || c != want {
			t.Errorf("%s: got %+v, %v; want %+v", tt.kind, c, err, want)
		}
	}
}

func TestOverridesAndAuth(t *testing.T) {
	for _, auth := range []map[string]string{{"NATS_TOKEN": " token "}, {"NATS_USER": " alice ", "NATS_PASS": " pwd "}, {"NATS_CREDS": " /usr/local/nats.creds "}} {
		auth["KIND"], auth["NATS_URL"] = "ALERTS_EVENT", " tls://test:4222 "
		auth["NATS_STREAM"], auth["NATS_FILTER"], auth["NATS_CONSUMER"] = " A ", " a.> ", " my-consumer "
		c, err := fromEnv(auth)
		if err != nil || c != (config{kind: "ALERTS_EVENT", url: "tls://test:4222", stream: "A", filter: "a.>", consumer: "my-consumer",
			token: strings.TrimSpace(auth["NATS_TOKEN"]), user: strings.TrimSpace(auth["NATS_USER"]), pass: strings.TrimSpace(auth["NATS_PASS"]), creds: strings.TrimSpace(auth["NATS_CREDS"])}) {
			t.Fatalf("unexpected override handling: %+v, %v", c, err)
		}
	}
}

func TestInvalidConfig(t *testing.T) {
	for _, tt := range []struct {
		env  map[string]string
		want string
	}{
		{nil, "KIND is required"},
		{map[string]string{"KIND": "  "}, "KIND is required"},
		{map[string]string{"KIND": "alerts_event"}, "got `alerts_event`"},
		{map[string]string{"KIND": "ALERTS_ADMIN", "NATS_USER": "u"}, "NATS_USER and NATS_PASS"},
		{map[string]string{"KIND": "ALERTS_ADMIN", "NATS_PASS": "p"}, "NATS_USER and NATS_PASS"},
		{map[string]string{"KIND": "ALERTS_ADMIN", "NATS_TOKEN": "t", "NATS_CREDS": "c"}, "Only one"},
		{map[string]string{"KIND": "ALERTS_ADMIN", "NATS_USER": "u", "NATS_PASS": "p", "NATS_TOKEN": "t"}, "Only one"},
		{map[string]string{"KIND": "ALERTS_ADMIN", "NATS_USER": "u", "NATS_PASS": "p", "NATS_CREDS": "c"}, "Only one"},
	} {
		if _, err := fromEnv(tt.env); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("want %q, got %v", tt.want, err)
		}
	}
}

func TestCredentialsNotLoggedInURL(t *testing.T) {
	for _, raw := range []string{"nats://secret@host:4222", "tls://worker:secret@host:4222", "host,secret@host", "nats://%zz:secret@host"} {
		if strings.Contains(logURL(raw), "secret") {
			t.Error("startup URL would expose credentials")
		}
	}
}

func TestStartupRejectsSeedOnlyCredentials(t *testing.T) {
	key, err := nkeys.CreateUser()
	if err != nil {
		t.Fatal(err)
	}
	defer key.Wipe()
	seed, err := key.Seed()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "incomplete.creds")
	if err := os.WriteFile(path, seed, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KIND", "ALERTS_EVENT")
	t.Setenv("NATS_USER", "")
	t.Setenv("NATS_PASS", "")
	t.Setenv("NATS_TOKEN", "")
	t.Setenv("NATS_CREDS", path)
	var out bytes.Buffer
	if err := run(logger{&out, &out}); err == nil || !strings.Contains(err.Error(), "failed to load NATS credentials") || out.Len() != 0 {
		t.Errorf("expected credential failure before connecting, got %v", err)
	}
}
