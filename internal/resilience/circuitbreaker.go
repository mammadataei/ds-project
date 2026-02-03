package resilience

import (
	"fmt"
	"sync"
	"time"
)

// CircuitState represents the state of a circuit breaker
type CircuitState int

const (
	// CircuitClosed allows requests through
	CircuitClosed CircuitState = iota
	// CircuitOpen fails fast without attempting
	CircuitOpen
	// CircuitHalfOpen allows test requests to check recovery
	CircuitHalfOpen
)

// String returns the string representation of the circuit state
func (s CircuitState) String() string {
	switch s {
	case CircuitClosed:
		return "closed"
	case CircuitOpen:
		return "open"
	case CircuitHalfOpen:
		return "half-open"
	default:
		return "unknown"
	}
}

// CircuitBreaker implements the circuit breaker pattern
type CircuitBreaker struct {
	mu              sync.RWMutex
	state           CircuitState
	failureCount    int
	successCount    int
	lastFailureTime time.Time

	// Configuration
	failureThreshold int
	successThreshold int
	cooldownPeriod   time.Duration
	minRequests      int

	// Time window for failure rate calculation
	timeWindow time.Duration
	requests   []requestRecord
}

type requestRecord struct {
	success   bool
	timestamp time.Time
}

// CircuitBreakerConfig holds configuration for the circuit breaker
type CircuitBreakerConfig struct {
	FailureThreshold int           // Failures before opening circuit (default: 5)
	SuccessThreshold int           // Successes before closing from half-open (default: 3)
	CooldownPeriod   time.Duration // Time before attempting recovery (default: 30s)
	MinRequests      int           // Minimum requests before checking threshold (default: 10)
	TimeWindow       time.Duration // Time window for failure calculation (default: 60s)
}

// DefaultCircuitBreakerConfig returns a default configuration
func DefaultCircuitBreakerConfig() CircuitBreakerConfig {
	return CircuitBreakerConfig{
		FailureThreshold: 5,
		SuccessThreshold: 3,
		CooldownPeriod:   30 * time.Second,
		MinRequests:      10,
		TimeWindow:       60 * time.Second,
	}
}

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(config CircuitBreakerConfig) *CircuitBreaker {
	return &CircuitBreaker{
		state:            CircuitClosed,
		failureThreshold: config.FailureThreshold,
		successThreshold: config.SuccessThreshold,
		cooldownPeriod:   config.CooldownPeriod,
		minRequests:      config.MinRequests,
		timeWindow:       config.TimeWindow,
		requests:         make([]requestRecord, 0),
	}
}

// Execute runs the given function if the circuit allows
func (cb *CircuitBreaker) Execute(operation func() error) error {
	if err := cb.canExecute(); err != nil {
		return err
	}

	err := operation()
	cb.recordResult(err == nil)
	return err
}

// canExecute checks if the circuit allows execution
func (cb *CircuitBreaker) canExecute() error {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case CircuitClosed:
		return nil
	case CircuitOpen:
		if time.Since(cb.lastFailureTime) > cb.cooldownPeriod {
			cb.state = CircuitHalfOpen
			cb.failureCount = 0
			cb.successCount = 0
			return nil
		}
		return fmt.Errorf("circuit breaker is open")
	case CircuitHalfOpen:
		return nil
	default:
		return fmt.Errorf("unknown circuit state")
	}
}

// recordResult records the result of an operation
func (cb *CircuitBreaker) recordResult(success bool) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	now := time.Now()

	// Clean up old requests outside the time window
	cutoff := now.Add(-cb.timeWindow)
	validRequests := make([]requestRecord, 0)
	for _, req := range cb.requests {
		if req.timestamp.After(cutoff) {
			validRequests = append(validRequests, req)
		}
	}
	cb.requests = validRequests

	// Add new request record
	cb.requests = append(cb.requests, requestRecord{
		success:   success,
		timestamp: now,
	})

	switch cb.state {
	case CircuitClosed:
		if success {
			cb.failureCount = 0
		} else {
			cb.failureCount++
			cb.lastFailureTime = now

			// Check if we should open the circuit
			if cb.shouldOpenCircuit() {
				cb.state = CircuitOpen
			}
		}

	case CircuitHalfOpen:
		if success {
			cb.successCount++
			if cb.successCount >= cb.successThreshold {
				cb.state = CircuitClosed
				cb.failureCount = 0
				cb.successCount = 0
			}
		} else {
			cb.state = CircuitOpen
			cb.lastFailureTime = now
		}
	}
}

// shouldOpenCircuit determines if the circuit should open based on failure rate
func (cb *CircuitBreaker) shouldOpenCircuit() bool {
	if len(cb.requests) < cb.minRequests {
		return false
	}

	failureCount := 0
	for _, req := range cb.requests {
		if !req.success {
			failureCount++
		}
	}

	failureRate := float64(failureCount) / float64(len(cb.requests))
	return failureRate > 0.5 // Open if failure rate > 50%
}

// State returns the current circuit state
func (cb *CircuitBreaker) State() CircuitState {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

// Stats returns statistics about the circuit breaker
func (cb *CircuitBreaker) Stats() map[string]interface{} {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	return map[string]interface{}{
		"state":          cb.state.String(),
		"failure_count":  cb.failureCount,
		"success_count":  cb.successCount,
		"total_requests": len(cb.requests),
	}
}
