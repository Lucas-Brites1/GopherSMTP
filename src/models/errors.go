package models

import "time"

type Operation_t int

const (
	BANNER Operation_t = iota
	EHLO
	AUTH
	DATA
	QUIT
)

type ErrorTracker struct {
	LastError     *ErrorEntry
	ErrorCount    int
	LastErrorCode int
	ErrorHistory  []ErrorEntry
}

type ErrorEntry struct {
	Timestamp time.Time
	Code      int
	Message   error
	Operation Operation_t // 'ehlo', 'auth' etc..
}

func (err *ErrorTracker) AddError(code int, message error, operation Operation_t) {
	errEntry := ErrorEntry{
		Timestamp: time.Now(),
		Code:      code,
		Message:   message,
		Operation: operation,
	}

	err.LastError = &errEntry
	err.ErrorCount++
	err.LastErrorCode = err.LastError.Code
	err.ErrorHistory = append(err.ErrorHistory, *err.LastError)
}
