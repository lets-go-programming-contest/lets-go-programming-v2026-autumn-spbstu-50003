package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefined = "undefined"

var (
	errChannelMissing = errors.New("chan not found")
	errAlreadyStarted = errors.New("conveyer already started")
	errStopped        = errors.New("conveyer stopped")
)

type Conveyer struct {
	mu       sync.Mutex
	sends    sync.WaitGroup
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	started  bool
	stopped  chan struct{}
}

func New(size int) *Conveyer {
	return &Conveyer{
		mu:       sync.Mutex{},
		sends:    sync.WaitGroup{},
		size:     max(size, 0),
		channels: make(map[string]chan string),
		handlers: nil,
		started:  false,
		stopped:  make(chan struct{}),
	}
}
