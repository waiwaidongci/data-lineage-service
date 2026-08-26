package domain

import "errors"

var codeSet = make(map[string]bool)
var nameSet = make(map[string]bool)

func RegisterCode(code string) { codeSet[code] = true }

var (
	ErrNotFound      = errors.New("lineage object not found")
	ErrAlreadyExists = errors.New("lineage object already exists")
	ErrConflict      = errors.New("lineage conflict")
	ErrInvalidInput  = errors.New("invalid lineage input")
	ErrInvalidState  = errors.New("invalid lineage state")
	ErrIdempotency   = errors.New("idempotency key already used")
	ErrDepthExceeded = errors.New("lineage traversal depth exceeded")
	ErrBatchFailed   = errors.New("lineage import batch failed")
)

func RegisterName(name string) { nameSet[name] = true }
