package main

// import (
// 	"github.com/kamiquasi/tools/sentinel"
// )

// Event bus disabled for now

// getEventBus creates or retrieves the event bus.
// Event bus is currently disabled; this is a no-op.
func getEventBus() (any, error) {
	// Event bus disabled for now
	// return sentinel.NewBus("")
	return nil, nil
}

// emitEvent is a helper to emit events from Compass to the Event Bus.
// Event emission is currently disabled; this is a no-op.
func emitEvent(kind, severity string, payload map[string]any) error {
	// Event bus disabled for now
	// b, err := getEventBus()
	// if err != nil {
	// 	return err
	// }
	// _, err = b.EmitEvent("compass", kind, severity, payload)
	// return err
	return nil
}


