package circuitbreaker

import (
	"context"
	"errors"
	"sync"
	"time"

	"go.uber.org/zap"
)

type State int

const (
	StateClosed State = iota
	StateOpen
	StateHalfOpen
)

var (
	ErrCircuitOpen     = errors.New("circuit breaker is open")
	ErrTooManyRequests = errors.New("too many requests in half-open state")
)

type Config struct {
	MaxRequests uint32
	Interval    time.Duration
	Timeout     time.Duration
	ReadyToTrip func(counts Counts) bool
}

type Counts struct {
	Requests             uint32
	TotalSuccesses       uint32
	TotalFailures        uint32
	ConsecutiveSuccesses uint32
	ConsecutiveFailures  uint32
}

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

func NewCircuitBreaker(name string, config Config, logger *zap.Logger) *CircuitBreaker {
	cb := &CircuitBreaker{
		name:   name,
		config: config,
		logger: logger,
		state:  StateClosed,
		expiry: time.Now().Add(config.Interval),
	}

	if cb.config.ReadyToTrip == nil {
		cb.config.ReadyToTrip = func(counts Counts) bool {
			return counts.ConsecutiveFailures > 5
		}
	}

	if cb.config.MaxRequests == 0 {
		cb.config.MaxRequests = 1
	}

	if cb.config.Interval == 0 {
		cb.config.Interval = 60 * time.Second
	}

	if cb.config.Timeout == 0 {
		cb.config.Timeout = 60 * time.Second
	}

	return cb
}

func (cb *CircuitBreaker) Execute(ctx context.Context, fn func() error) error {
	if err := cb.beforeRequest(); err != nil {
		return err
	}

	err := fn()

	cb.afterRequest(err == nil)

	return err
}

func (cb *CircuitBreaker) beforeRequest() error {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	now := time.Now()
	state := cb.state

	if state == StateClosed && cb.expiry.Before(now) {
		cb.counts = Counts{}
		cb.expiry = now.Add(cb.config.Interval)
	}

	switch state {
	case StateOpen:
		if cb.expiry.Before(now) {
			cb.setState(StateHalfOpen)
			cb.logger.Info("circuit breaker transitioning to half-open",
				zap.String("name", cb.name),
			)
			return nil
		}
		return ErrCircuitOpen

	case StateHalfOpen:
		if cb.counts.Requests >= cb.config.MaxRequests {
			return ErrTooManyRequests
		}

	case StateClosed:
		return nil
	}

	cb.counts.Requests++
	return nil
}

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

func (cb *CircuitBreaker) onSuccess(state State, now time.Time) {
	cb.counts.TotalSuccesses++
	cb.counts.ConsecutiveSuccesses++
	cb.counts.ConsecutiveFailures = 0

	switch state {
	case StateHalfOpen:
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

func (cb *CircuitBreaker) onFailure(state State, now time.Time) {
	cb.counts.TotalFailures++
	cb.counts.ConsecutiveFailures++
	cb.counts.ConsecutiveSuccesses = 0

	switch state {
	case StateClosed:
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
		cb.setState(StateOpen)
		cb.expiry = now.Add(cb.config.Timeout)
		cb.logger.Warn("circuit breaker reopened after failure in half-open state",
			zap.String("name", cb.name),
		)
	}
}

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

func (cb *CircuitBreaker) GetState() State {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

func (cb *CircuitBreaker) GetCounts() Counts {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.counts
}

func (cb *CircuitBreaker) OnStateChange(fn func(name string, from State, to State)) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.onStateChange = fn
}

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
