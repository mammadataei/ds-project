package resilience

import (
	"errors"
	"testing"
	"time"
)

func TestCircuitBreakerStateTransitions(t *testing.T) {
	config := DefaultCircuitBreakerConfig()
	config.MinRequests = 3
	config.FailureThreshold = 2
	cb := NewCircuitBreaker(config)

	// Start closed
	if cb.State() != CircuitClosed {
		t.Errorf("Expected initial state to be Closed, got %v", cb.State())
	}

	// Simulate failures
	for i := 0; i < 5; i++ {
		err := cb.Execute(func() error { return errors.New("failure") })
		if err == nil {
			t.Error("Expected error from failing operation")
		}
	}

	// Circuit should now be open
	if cb.State() != CircuitOpen {
		t.Errorf("Expected state to be Open, got %v", cb.State())
	}

	// Verify circuit opens fast
	err := cb.Execute(func() error { return nil })
	if err == nil || err.Error() != "circuit breaker is open" {
		t.Errorf("Expected circuit breaker to be open, got error: %v", err)
	}
}

func TestCircuitBreakerSuccessPath(t *testing.T) {
	cb := NewCircuitBreaker(DefaultCircuitBreakerConfig())

	// Execute successful operations
	for i := 0; i < 10; i++ {
		err := cb.Execute(func() error { return nil })
		if err != nil {
			t.Errorf("Unexpected error on successful operation: %v", err)
		}
	}

	// Circuit should remain closed
	if cb.State() != CircuitClosed {
		t.Errorf("Expected state to be Closed after successes, got %v", cb.State())
	}
}

func TestCircuitBreakerHalfOpenRecovery(t *testing.T) {
	config := DefaultCircuitBreakerConfig()
	config.MinRequests = 2
	config.CooldownPeriod = 100 * time.Millisecond
	cb := NewCircuitBreaker(config)

	// Open the circuit
	for i := 0; i < 5; i++ {
		cb.Execute(func() error { return errors.New("failure") })
	}

	if cb.State() != CircuitOpen {
		t.Fatalf("Expected circuit to be open, got %v", cb.State())
	}

	// Wait for cooldown period
	time.Sleep(150 * time.Millisecond)

	// First request should be allowed (half-open)
	err := cb.Execute(func() error { return nil })
	if err != nil {
		t.Errorf("Expected successful operation in half-open state, got: %v", err)
	}

	// Should be in half-open state, need more successes to close
	if cb.State() == CircuitClosed {
		t.Error("Circuit closed too early, should require multiple successes")
	}
}

func TestCircuitBreakerStats(t *testing.T) {
	cb := NewCircuitBreaker(DefaultCircuitBreakerConfig())

	// Execute some operations
	cb.Execute(func() error { return nil })
	cb.Execute(func() error { return errors.New("failure") })

	stats := cb.Stats()

	if stats["state"] != "closed" {
		t.Errorf("Expected state 'closed', got %v", stats["state"])
	}

	if stats["total_requests"] != 2 {
		t.Errorf("Expected 2 total requests, got %v", stats["total_requests"])
	}
}

func TestDefaultCircuitBreakerConfig(t *testing.T) {
	config := DefaultCircuitBreakerConfig()

	if config.FailureThreshold != 5 {
		t.Errorf("Expected FailureThreshold 5, got %d", config.FailureThreshold)
	}

	if config.CooldownPeriod != 30*time.Second {
		t.Errorf("Expected CooldownPeriod 30s, got %v", config.CooldownPeriod)
	}

	if config.MinRequests != 10 {
		t.Errorf("Expected MinRequests 10, got %d", config.MinRequests)
	}
}

func TestCircuitStateString(t *testing.T) {
	tests := []struct {
		state    CircuitState
		expected string
	}{
		{CircuitClosed, "closed"},
		{CircuitOpen, "open"},
		{CircuitHalfOpen, "half-open"},
		{CircuitState(999), "unknown"},
	}

	for _, tc := range tests {
		if tc.state.String() != tc.expected {
			t.Errorf("Expected state %v to return '%s', got '%s'", tc.state, tc.expected, tc.state.String())
		}
	}
}
