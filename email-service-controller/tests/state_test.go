package tests

import (
	"testing"

	"github.com/example/managed-email-platform/email-service-controller/pkg/state"
)

func TestCanTransition(t *testing.T) {
	if !state.CanTransition(state.Requested, state.Provisioning) {
		t.Fatal("requested should transition to provisioning")
	}
	if state.CanTransition(state.Deleted, state.Running) {
		t.Fatal("deleted must not transition to running")
	}
}
