// SPDX-License-Identifier: Apache-2.0

package aicall

import (
	"log/slog"
	"testing"
	"testing/synctest"
	"time"
)

func TestPhaseTimeoutUpdatesAWaitingWatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		session := &Session{
			cfg: Config{NoInput: 3 * time.Second}, log: slog.Default(),
			done: make(chan struct{}), events: make(chan Event, 1),
			noInputChanged: make(chan struct{}),
		}
		go session.awaitCallerOrDeadAir(0)
		synctest.Wait()

		time.Sleep(2 * time.Second)
		session.setNoInputTimeout(5 * time.Second)
		synctest.Wait()
		time.Sleep(2 * time.Second)
		synctest.Wait()
		if len(session.events) != 0 {
			t.Fatal("the previous phase's 3-second timeout fired")
		}
		time.Sleep(time.Second)
		synctest.Wait()
		select {
		case event := <-session.events:
			if event.Type != EventTypeNoInput {
				t.Fatalf("event = %s, want NO_INPUT", event.Type)
			}
		default:
			t.Fatal("the 5-second deadline did not fire")
		}
		close(session.done)
	})
}
