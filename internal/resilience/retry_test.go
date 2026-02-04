package resilience

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetryWithBackoffSuccess(t *testing.T) {
	config := RetryConfig{
		MaxRetries:   3,
		InitialDelay: 10 * time.Millisecond,
		MaxDelay:     100 * time.Millisecond,
		JitterFactor: 0,
	}

	attempts := 0
	ctx := context.Background()

	err := RetryWithBackoff(ctx, config, func() error {
		attempts++
		if attempts < 2 {
			return errors.New("temporary failure")
		}
		return nil
	})

	if err != nil {
		t.Errorf("Expected success after retry, got: %v", err)
	}

	if attempts != 2 {
		t.Errorf("Expected 2 attempts, got %d", attempts)
	}
}

func TestRetryWithBackoffMaxRetriesExceeded(t *testing.T) {
	config := RetryConfig{
		MaxRetries:   2,
		InitialDelay: 10 * time.Millisecond,
		MaxDelay:     100 * time.Millisecond,
		JitterFactor: 0,
	}

	attempts := 0
	ctx := context.Background()

	err := RetryWithBackoff(ctx, config, func() error {
		attempts++
		return errors.New("persistent failure")
	})

	if err == nil {
		t.Error("Expected error after max retries exceeded")
	}

	if attempts != 3 { // 1 initial + 2 retries = 3 attempts
		t.Errorf("Expected 3 attempts, got %d", attempts)
	}
}

func TestRetryWithBackoffPermanentError(t *testing.T) {
	config := DefaultRetryConfig()
	ctx := context.Background()

	permanentErr := errors.New("permanent failure")
	attempts := 0

	err := RetryWithBackoff(ctx, config, func() error {
		attempts++
		return &PermanentError{Err: permanentErr}
	})

	if err == nil {
		t.Error("Expected error to be returned")
	}

	if attempts != 1 {
		t.Errorf("Expected 1 attempt for permanent error, got %d", attempts)
	}
}

func TestRetryWithBackoffContextCancellation(t *testing.T) {
	config := DefaultRetryConfig()
	ctx, cancel := context.WithCancel(context.Background())

	attempts := 0
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()

	err := RetryWithBackoff(ctx, config, func() error {
		attempts++
		time.Sleep(100 * time.Millisecond)
		return errors.New("failure")
	})

	if !errors.Is(err, context.Canceled) {
		t.Errorf("Expected context canceled error, got: %v", err)
	}
}

func TestIsPermanentError(t *testing.T) {
	normalErr := errors.New("normal error")
	permanentErr := &PermanentError{Err: errors.New("permanent")}

	if IsPermanentError(normalErr) {
		t.Error("Normal error should not be permanent")
	}

	if !IsPermanentError(permanentErr) {
		t.Error("PermanentError should be detected as permanent")
	}
}

func TestCalculateJitter(t *testing.T) {
	delay := 100 * time.Millisecond

	// With jitter factor > 0, should return a value <= delay
	jittered := calculateJitter(delay, 1.0)
	if jittered < 0 || jittered > delay {
		t.Errorf("Jittered delay %v should be between 0 and %v", jittered, delay)
	}

	// With jitter factor <= 0, should return original delay
	noJitter := calculateJitter(delay, 0)
	if noJitter != delay {
		t.Errorf("Without jitter, expected %v, got %v", delay, noJitter)
	}
}

func TestDefaultRetryConfig(t *testing.T) {
	config := DefaultRetryConfig()

	if config.MaxRetries != 5 {
		t.Errorf("Expected MaxRetries 5, got %d", config.MaxRetries)
	}

	if config.InitialDelay != 100*time.Millisecond {
		t.Errorf("Expected InitialDelay 100ms, got %v", config.InitialDelay)
	}

	if config.MaxDelay != 5*time.Second {
		t.Errorf("Expected MaxDelay 5s, got %v", config.MaxDelay)
	}
}

func TestPermanentErrorUnwrap(t *testing.T) {
	underlying := errors.New("underlying error")
	permanent := &PermanentError{Err: underlying}

	if permanent.Error() != "underlying error" {
		t.Error("PermanentError.Error() should return underlying error message")
	}

	if !errors.Is(permanent.Unwrap(), underlying) {
		t.Error("PermanentError.Unwrap() should return underlying error")
	}
}
