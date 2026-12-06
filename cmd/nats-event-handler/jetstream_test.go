package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// Start an isolated broker on an ephemeral port. Never touch an existing
// developer stream/consumer, even if the machine has a running NATS service.
func startBroker(t *testing.T) string {
	t.Helper()
	bin, err := exec.LookPath("nats-server")
	if err != nil {
		t.Skip("install nats-server on PATH to run the JetStream integration test")
	}
	dir := t.TempDir()
	cmd := exec.CommandContext(t.Context(), bin, "-js", "-a", "127.0.0.1", "-p", "-1", "-sd", dir, "--ports_file_dir", dir, "--auth", "test-token")
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	path := filepath.Join(dir, fmt.Sprintf("nats-server_%d.ports", cmd.Process.Pid))
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		b, _ := os.ReadFile(path)
		var ports struct{ Nats []string }
		if json.Unmarshal(b, &ports) == nil && len(ports.Nats) > 0 {
			return ports.Nats[0]
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("broker did not advertise a client port")
	return ""
}

func TestJetStreamWorker(t *testing.T) {
	if os.Getenv("DOMUS_TEST_WORKER_SUBPROCESS") == "1" {
		main()
		return
	}
	if testing.Short() {
		t.Skip("JetStream integration")
	}
	url := startBroker(t)
	t.Setenv("KIND", "ALERTS_EVENT")
	t.Setenv("NATS_URL", url)
	t.Setenv("NATS_TOKEN", "test-token")
	for _, k := range []string{"NATS_CREDS", "NATS_USER", "NATS_PASS", "NATS_FILTER", "NATS_CONSUMER", "NATS_STREAM", "DB_READ_HOSTS", "DB_WRITE_URL"} {
		t.Setenv(k, "")
	}
	t.Setenv("DB_CONNECTION", "sqlite")
	t.Setenv("DATABASE_URL", "sqlite:"+t.TempDir()+"/worker.sqlite")
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		t.Fatal(err)
	}
	nc, err := nats.Connect(url, nats.Token(cfg.token))
	if err != nil {
		t.Fatal(err)
	}
	defer nc.Close()
	js, err := jetstream.New(nc)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	if _, err := ensureConsumer(ctx, js, cfg); err == nil {
		t.Fatal("worker should not create a missing stream")
	}
	stream, err := js.CreateStream(ctx, jetstream.StreamConfig{Name: cfg.stream, Subjects: []string{"keycloak.alerts.>"}})
	if err != nil {
		t.Fatal(err)
	}
	const eventSubject = "keycloak.alerts.event.LOGIN"
	publish := func(subject, data string) uint64 {
		t.Helper()
		ack, err := js.Publish(ctx, subject, []byte(data))
		if err != nil {
			t.Fatal(err)
		}
		return ack.Sequence
	}
	publish(eventSubject, "before durable")
	var seq uint64
	for i, sig := range []syscall.Signal{syscall.SIGTERM, syscall.SIGINT} {
		body := fmt.Sprintf("event %d", i)
		if i == 1 {
			// Publish while disconnected and change the requested filter. A
			// restart must bind, not update or recreate, the same durable.
			seq = publish(eventSubject, body)
			t.Setenv("NATS_FILTER", "keycloak.alerts.admin-event.>")
		}
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestJetStreamWorker$")
		cmd.Env = append(os.Environ(), "DOMUS_TEST_WORKER_SUBPROCESS=1")
		cmd.Stderr = os.Stderr
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if cmd.ProcessState == nil {
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
			}
		})
		d := json.NewDecoder(stdout)
		read := func(name string) map[string]any {
			t.Helper()
			var fields map[string]any
			if err := d.Decode(&fields); err != nil || fields["msg"] != name {
				t.Fatalf("want %q, got %v, %v", name, fields, err)
			}
			return fields
		}
		read("nats.connecting")
		read("nats.consumer.ready")
		read("nats.consumer.listening")
		if i == 0 {
			publish("keycloak.alerts.admin-event.DELETE", "filtered out")
			seq = publish(eventSubject, body)
		}
		event := read("nats.event")
		if event["event"] != body || event["seq"] != float64(seq) || event["redelivered"] != false {
			t.Fatalf("unexpected delivery: %v", event)
		}
		if err := cmd.Process.Signal(sig); err != nil {
			t.Fatal(err)
		}
		shutdown := read("nats.shutdown")
		if shutdown["signal"] != []string{"SIGTERM", "SIGINT"}[i] {
			t.Fatal(shutdown)
		}
		if err := cmd.Wait(); err != nil {
			t.Fatal(err)
		}
		consumer, err := stream.Consumer(ctx, cfg.consumer)
		if err != nil {
			t.Fatal(err)
		}
		info := consumer.CachedInfo()
		if info.Config.AckPolicy != jetstream.AckExplicitPolicy || info.Config.DeliverPolicy != jetstream.DeliverNewPolicy ||
			info.Config.FilterSubject != cfg.filter || info.NumAckPending != 0 || info.AckFloor.Stream != seq {
			t.Fatalf("wrong durable config or checkpoint: %+v", info)
		}
	}
}
