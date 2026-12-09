// Exercise the separately patched NATS server using its upstream Go client.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/nats-io/nats-server/v2/server/sysmem"
	"github.com/nats-io/nats.go"
)

func run(ctx context.Context, broker, monitor string) error {
	var nc *nats.Conn
	for {
		var err error
		nc, err = nats.Connect(broker, nats.Timeout(time.Second), nats.NoReconnect())
		if err == nil {
			break
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("connect to NATS: %w", err)
		case <-time.After(100 * time.Millisecond):
		}
	}
	defer nc.Close()
	const core, durable, stream = "qnx.smoke.core", "qnx.smoke.durable", "QNX_SMOKE"
	payload := []byte("Go on QNX OS 8.0")
	sub, err := nc.SubscribeSync(core)
	if err != nil {
		return err
	}
	if err = nc.FlushWithContext(ctx); err != nil {
		return err
	}
	if err = nc.Publish(core, payload); err != nil {
		return err
	}
	received, err := sub.NextMsgWithContext(ctx)
	if err != nil || !bytes.Equal(received.Data, payload) {
		return fmt.Errorf("unexpected Core NATS message: %v, %v", received, err)
	}
	fmt.Println("PASS Core NATS publish/subscribe on guest loopback")

	js, err := nc.JetStream()
	if err != nil {
		return err
	}
	if _, err = js.AddStream(&nats.StreamConfig{Name: stream, Subjects: []string{durable}, Storage: nats.FileStorage}, nats.Context(ctx)); err != nil {
		return err
	}
	ack, err := js.Publish(durable, payload, nats.Context(ctx))
	if err != nil {
		return err
	}
	stored, err := js.GetMsg(stream, ack.Sequence, nats.Context(ctx))
	if err != nil || !bytes.Equal(stored.Data, payload) {
		return fmt.Errorf("unexpected stored message: %v, %v", stored, err)
	}
	fmt.Printf("PASS JetStream file-backed publish/read (sequence %d)\n", ack.Sequence)

	req, err := http.NewRequestWithContext(ctx, "GET", monitor+"/varz", nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("NATS /varz: %s", resp.Status)
	}
	var stats struct {
		Version string  `json:"version"`
		Mem     int64   `json:"mem"`
		CPU     float64 `json:"cpu"`
		JS      struct {
			Config struct {
				MaxMemory int64 `json:"max_memory"`
				MaxStore  int64 `json:"max_storage"`
			} `json:"config"`
		} `json:"jetstream"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		return err
	}
	if stats.Version != "2.15.3" || stats.Mem <= 0 || stats.CPU < 0 || stats.JS.Config.MaxStore <= 0 {
		return fmt.Errorf("unexpected NATS /varz data: %+v", stats)
	}
	ram := sysmem.Memory()
	if ram <= 0 || stats.JS.Config.MaxMemory != ram/4*3 {
		return fmt.Errorf("unexpected JetStream memory limit %d for %d bytes of guest RAM", stats.JS.Config.MaxMemory, ram)
	}
	fmt.Printf("PASS /varz: NATS %s, RSS=%d bytes, CPU=%.2f%%, JetStream memory=%d bytes, storage=%d bytes\n",
		stats.Version, stats.Mem, stats.CPU, stats.JS.Config.MaxMemory, stats.JS.Config.MaxStore)
	fmt.Printf("PASS JetStream selected 75%% of %d bytes of usable guest RAM\n", ram)
	return nil
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "Usage: nats-smoke nats://broker http://monitor")
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := run(ctx, os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
