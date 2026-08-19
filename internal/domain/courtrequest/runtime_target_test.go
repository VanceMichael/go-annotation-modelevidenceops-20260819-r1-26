package courtrequest

import (
	"testing"
	"time"
)

func TestCourtRequestRejectsSkippedLifecycleStages(t *testing.T) {
	now := time.Date(2026, 8, 19, 3, 0, 0, 0, time.UTC)
	value := validValue(now)
	if value.Status != StatusReceived {
		t.Fatalf("unexpected start: %s", value.Status)
	}
	if _, err := value.Transition(StatusFulfilled, now.Add(time.Minute)); err == nil {
		t.Fatal("lifecycle accepted a skipped transition")
	}
}
