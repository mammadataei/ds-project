package resilience

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"
)

// PermanentError indicates that an error should not be retried
type PermanentError struct {
	Err error
}

func (e *PermanentError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return "permanent error"
}

func (e *PermanentError) Unwrap() error {
	return e.Err
}

// IsPermanentError checks if an error is a permanent (non-retryable) error
func IsPermanentError(err error) bool {
	var permanent *PermanentError
	return errors.As(err, &permanent)
}

// RetryConfig holds configuration for retry behavior
type RetryConfig struct {
	MaxRetries   int
	InitialDelay time.Duration
	MaxDelay     time.Duration
	JitterFactor float64
}

// DefaultRetryConfig returns a default retry configuration
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:   5,
		InitialDelay: 100 * time.Millisecond,
		MaxDelay:     5 * time.Second,
		JitterFactor: 1.0,
	}
}

// RetryWithBackoff executes an operation with exponential backoff retry
func RetryWithBackoff(ctx context.Context, config RetryConfig, operation func() error) error {
	var lastErr error
	delay := config.InitialDelay

	for attempt := 0; attempt <= config.MaxRetries; attempt++ {
		// Check if context is cancelled
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Execute the operation
		err := operation()
		if err == nil {
			return nil
		}

		// Check if this is a permanent error (should not retry)
		var permErr *PermanentError
		if errors.As(err, &permErr) {
			return permErr.Unwrap()
		}

		lastErr = err

		// Don't retry after the last attempt
		if attempt >= config.MaxRetries {
			break
		}

		// Calculate delay with jitter
		sleepDuration := calculateJitter(delay, config.JitterFactor)

		// Wait before retrying, respecting context cancellation
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(sleepDuration):
		}

		// Exponential backoff: double the delay, capped at max
		delay = min(delay*2, config.MaxDelay)
	}

	return fmt.Errorf("max retries exceeded (%d): %w", config.MaxRetries, lastErr)
}

// calculateJitter adds random jitter to the delay
func calculateJitter(delay time.Duration, jitterFactor float64) time.Duration {
	if jitterFactor <= 0 {
		return delay
	}

	// Full jitter: random value between 0 and delay
	jitter := time.Duration(float64(delay) * jitterFactor)
	if jitter > 0 {
		return time.Duration(rand.Int63n(int64(jitter)))
	}
	return delay
}

func min(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}
