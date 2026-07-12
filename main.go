// Command recur-plugin-template is a skeleton recur trigger plugin.
//
// A trigger plugin is a subprocess that recur launches. It reads its trigger
// configuration as JSON from stdin, dials the daemon at RECUR_SOCKET using the
// plugin SDK, and reports fired events for the trigger named by
// RECUR_TRIGGER_ID. Replace the body below with your trigger's event source.
package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"os"

	pluginsdk "github.com/directedbits/recur/pkg/plugin-sdk"
)

// pluginInput is the JSON payload recur writes to the plugin's stdin.
type pluginInput struct {
	TriggerType string         `json:"trigger_type"`
	Options     map[string]any `json:"options"`
	Config      map[string]any `json:"config"`
}

func main() {
	log.SetPrefix("recur-plugin-template: ")
	log.SetFlags(0)

	var input pluginInput
	if err := json.NewDecoder(os.Stdin).Decode(&input); err != nil && err != io.EOF {
		log.Fatalf("reading stdin: %v", err)
	}

	socketPath := os.Getenv("RECUR_SOCKET")
	triggerID := os.Getenv("RECUR_TRIGGER_ID")
	if socketPath == "" || triggerID == "" {
		log.Fatal("RECUR_SOCKET and RECUR_TRIGGER_ID must be set")
	}

	client, err := pluginsdk.Connect(socketPath)
	if err != nil {
		log.Fatalf("connecting to daemon: %v", err)
	}
	defer func() { _ = client.Close() }()

	// TODO: replace this with your trigger's event loop. For each event, report
	// it to the daemon with the trigger's context variables:
	resp, err := client.Service.ReportTriggerEvent(context.Background(), &pluginsdk.ReportTriggerEventRequest{
		TriggerId: triggerID,
		Context:   map[string]string{},
	})
	if err != nil {
		log.Fatalf("reporting event: %v", err)
	}
	if !resp.Accepted {
		log.Printf("event rejected: %s", resp.Error)
	}
}
