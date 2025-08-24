// Package att (leaktest All The things!) extends fortyw2's leaktest by wrapping it in an ErrorReporter.
// When using leaktest for actual tests, the original should be used, passing a *testing.T or *testing.B to it, for
// proper error reporting and test failure. If you want to use this in your own programs, however,
// possibly only for a few moments or in certain modes, this package helps make that trivially easy.
package att

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/fortytw2/leaktest"
)

// ErrorReporter is a goro-safe leaktest.ErrorReporter. Use New() as the zero value is unsafe.
type ErrorReporter struct {
	errors []error
	lock   sync.RWMutex
}

// New returns a reference to an initialized ErrorReporter
func New() *ErrorReporter {
	return &ErrorReporter{
		errors: make([]error, 0),
	}
}

// Append is an error appender.
func (m *ErrorReporter) Append(e error) {
	m.lock.Lock()
	defer m.lock.Unlock()
	m.errors = append(m.errors, e)
}

// Errorf is a formatted error appender, satisfying leaktest.ErrorReporter.
func (m *ErrorReporter) Errorf(format string, a ...any) {
	m.Append(fmt.Errorf(format, a...))
}

// Errors returns a slice of the accumulated errors.
func (m *ErrorReporter) Errors() []error {
	m.lock.RLock()
	defer m.lock.RUnlock()
	return m.errors
}

// Count returns the number of accumulated errors.
func (m *ErrorReporter) Count() int {
	m.lock.RLock()
	defer m.lock.RUnlock()
	return len(m.errors)
}

// Dump will Println all of the accumulated errors.
func (m *ErrorReporter) Dump() {
	m.lock.RLock()
	defer m.lock.RUnlock()
	for _, e := range m.errors {
		fmt.Println(e)
	}
}

// DumpLog will Println all of the accumulated errors to the specified Logger
func (m *ErrorReporter) DumpLog(log *log.Logger) {
	m.lock.RLock()
	defer m.lock.RUnlock()
	for _, e := range m.errors {
		log.Println(e)
	}
}

// Reset removes all accumulated errors. Generally only useful in sync.Pool situations.
func (m *ErrorReporter) Reset() {
	m.lock.Lock()
	defer m.lock.Unlock()
	m.errors = make([]error, 0)
}

// Check is a passthtough from leaktest.Check.
func (m *ErrorReporter) Check() func() {
	return leaktest.Check(m)
}

// CheckTimeout is a passthtough from leaktest.CheckTimeout.
func (m *ErrorReporter) CheckTimeout(timeout time.Duration) func() {
	return leaktest.CheckTimeout(m, timeout)
}

// CheckContext is a passthtough from leaktest.CheckContext.
func (m *ErrorReporter) CheckContext(ctx context.Context) func() {
	return leaktest.CheckContext(ctx, m)
}
