package circuitbreaker

import (
	"context"
	"errors"
	"sync"
	"time"

	"go.uber.org/zap"
)

// State representasi dari circuit breaker state
type State int

const (
	StateClosed State = iota
	StateOpen
	StateHalfOpen
)

var (
	// ErrCircuitOpen menandakan circuit breaker sedang open
	ErrCircuitOpen = errors.New("circuit breaker is open")
	// ErrTooManyRequests menandakan terlalu banyak request di half-open state
	ErrTooManyRequests = errors.New("too many requests in half-open state")
)

// Config untuk circuit breaker
type Config struct {
	// MaxRequests adalah jumlah maksimum request yang diizinkan saat half-open
	MaxRequests uint32
	// Interval adalah periode dimana failure count direset (closed state)
	Interval time.Duration
	// Timeout adalah durasi circuit breaker akan tetap open sebelum half-open
	Timeout time.Duration
	// ReadyToTrip adalah fungsi untuk menentukan apakah circuit harus dibuka
	// Menerima counts sebagai parameter dan return true jika circuit harus open
	ReadyToTrip func(counts Counts) bool
}

// Counts menyimpan statistik circuit breaker
type Counts struct {
	Requests             uint32
	TotalSuccesses       uint32
	TotalFailures        uint32
	ConsecutiveSuccesses uint32
	ConsecutiveFailures  uint32
}

// CircuitBreaker implementasi circuit breaker pattern
type CircuitBreaker struct {
	name          string
	config        Config
	state         State
	counts        Counts
	expiry        time.Time
	mu            sync.RWMutex
	logger        *zap.Logger
	onStateChange func(name string, from State, to State)
}

// NewCircuitBreaker membuat instance baru circuit breaker
func NewCircuitBreaker(name string, config Config, logger *zap.Logger) *CircuitBreaker {
	cb := &CircuitBreaker{
		name:   name,
		config: config,
		logger: logger,
		state:  StateClosed,
		expiry: time.Now().Add(config.Interval),
	}

	// Default ReadyToTrip function: open circuit jika 5 consecutive failures
	if cb.config.ReadyToTrip == nil {
		cb.config.ReadyToTrip = func(counts Counts) bool {
			return counts.ConsecutiveFailures > 5
		}
	}

	// Default MaxRequests untuk half-open state
	if cb.config.MaxRequests == 0 {
		cb.config.MaxRequests = 1
	}

	// Default Interval
	if cb.config.Interval == 0 {
		cb.config.Interval = 60 * time.Second
	}

	// Default Timeout
	if cb.config.Timeout == 0 {
		cb.config.Timeout = 60 * time.Second
	}

	return cb
}

// Execute menjalankan fungsi dengan proteksi circuit breaker
func (cb *CircuitBreaker) Execute(ctx context.Context, fn func() error) error {
	// Check jika circuit breaker mengizinkan request
	if err := cb.beforeRequest(); err != nil {
		return err
	}

	// Jalankan fungsi
	err := fn()

	// Update counts berdasarkan hasil
	cb.afterRequest(err == nil)

	return err
}

// beforeRequest dipanggil sebelum request dieksekusi
func (cb *CircuitBreaker) beforeRequest() error {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	now := time.Now()
	state := cb.state

	// Jika dalam closed state dan interval sudah lewat, reset counts
	if state == StateClosed && cb.expiry.Before(now) {
		cb.counts = Counts{}
		cb.expiry = now.Add(cb.config.Interval)
	}

	switch state {
	case StateOpen:
		// Cek apakah sudah waktunya untuk half-open
		if cb.expiry.Before(now) {
			cb.setState(StateHalfOpen)
			cb.logger.Info("circuit breaker transitioning to half-open",
				zap.String("name", cb.name),
			)
			return nil
		}
		return ErrCircuitOpen

	case StateHalfOpen:
		// Batasi jumlah request di half-open state
		if cb.counts.Requests >= cb.config.MaxRequests {
			return ErrTooManyRequests
		}

	case StateClosed:
		// Allow request
		return nil
	}

	cb.counts.Requests++
	return nil
}

// afterRequest dipanggil setelah request selesai
func (cb *CircuitBreaker) afterRequest(success bool) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	now := time.Now()
	state := cb.state

	if success {
		cb.onSuccess(state, now)
	} else {
		cb.onFailure(state, now)
	}
}

// onSuccess handler untuk successful request
func (cb *CircuitBreaker) onSuccess(state State, now time.Time) {
	cb.counts.TotalSuccesses++
	cb.counts.ConsecutiveSuccesses++
	cb.counts.ConsecutiveFailures = 0

	switch state {
	case StateHalfOpen:
		// Jika sudah cukup request sukses di half-open, tutup circuit
		if cb.counts.ConsecutiveSuccesses >= cb.config.MaxRequests {
			cb.setState(StateClosed)
			cb.counts = Counts{}
			cb.expiry = now.Add(cb.config.Interval)
			cb.logger.Info("circuit breaker closed after successful recovery",
				zap.String("name", cb.name),
			)
		}
	}
}

// onFailure handler untuk failed request
func (cb *CircuitBreaker) onFailure(state State, now time.Time) {
	cb.counts.TotalFailures++
	cb.counts.ConsecutiveFailures++
	cb.counts.ConsecutiveSuccesses = 0

	switch state {
	case StateClosed:
		// Cek apakah perlu membuka circuit
		if cb.config.ReadyToTrip(cb.counts) {
			cb.setState(StateOpen)
			cb.expiry = now.Add(cb.config.Timeout)
			cb.logger.Error("circuit breaker opened due to failures",
				zap.String("name", cb.name),
				zap.Uint32("consecutive_failures", cb.counts.ConsecutiveFailures),
				zap.Uint32("total_failures", cb.counts.TotalFailures),
			)
		}

	case StateHalfOpen:
		// Jika gagal di half-open, buka circuit lagi
		cb.setState(StateOpen)
		cb.expiry = now.Add(cb.config.Timeout)
		cb.logger.Warn("circuit breaker reopened after failure in half-open state",
			zap.String("name", cb.name),
		)
	}
}

// setState mengubah state circuit breaker
func (cb *CircuitBreaker) setState(state State) {
	if cb.state == state {
		return
	}

	oldState := cb.state
	cb.state = state

	if cb.onStateChange != nil {
		cb.onStateChange(cb.name, oldState, state)
	}
}

// GetState mengembalikan state saat ini
func (cb *CircuitBreaker) GetState() State {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

// GetCounts mengembalikan counts saat ini
func (cb *CircuitBreaker) GetCounts() Counts {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.counts
}

// OnStateChange mengatur callback ketika state berubah
func (cb *CircuitBreaker) OnStateChange(fn func(name string, from State, to State)) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.onStateChange = fn
}

// String representasi state dalam string
func (s State) String() string {
	switch s {
	case StateClosed:
		return "closed"
	case StateOpen:
		return "open"
	case StateHalfOpen:
		return "half-open"
	default:
		return "unknown"
	}
}
