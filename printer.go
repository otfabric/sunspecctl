// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"io"
	"runtime/debug"
	"sync/atomic"
	"time"
)

// What serve prints waits for its output in a queue of printQueueSize records;
// when serve stops, it waits at most printDrainTimeout for each queue to be
// written. Variables for the tests.
var (
	printQueueSize    = 1024
	printDrainTimeout = 2 * time.Second
)

// printer writes the records of serve on a goroutine of its own. The client
// writes and the Modbus server's warnings come from the server's goroutines,
// one per connection, none of which may wait for the output: a standard
// output that does not take it (a pipe whose reader stopped, a paused
// terminal) would hold up every client. A record that finds the queue full is
// dropped and counted; the next record queued carries the count, and the
// writer writes the notice that gap() returns for it first.
type printer struct {
	w      io.Writer
	gap    func(n int64) []byte // the notice of n dropped records
	failed func(v any)          // a write that did not return normally; may be nil
	items  chan printItem
	stop   chan struct{} // closed by close: write what is queued, then end
	done   chan struct{} // closed when the writer has ended

	pending   atomic.Int64 // dropped since the last record queued
	dropped   atomic.Int64 // dropped in all
	queued    atomic.Int64 // records queued
	written   atomic.Int64 // records written
	abandoned atomic.Bool  // close gave up waiting: write nothing more
}

// printItem is a record, the number of records dropped just before it, and
// where to send the result of its write, if anywhere.
type printItem struct {
	write   func(io.Writer) error
	dropped int64
	result  chan<- error
}

func newPrinter(w io.Writer, queue int, gap func(int64) []byte, failed func(any)) *printer {
	p := &printer{w: w, gap: gap, failed: failed, items: make(chan printItem, queue), stop: make(chan struct{}), done: make(chan struct{})}
	go p.run()
	return p
}

// add queues data without blocking. Several goroutines may call it at once.
func (p *printer) add(data []byte) {
	p.addFunc(func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	}, nil)
}

// Write queues a copy of data as one record, without blocking, and never
// fails: printer is the io.Writer of code that must not wait for the output.
func (p *printer) Write(data []byte) (int, error) {
	p.add(append([]byte(nil), data...))
	return len(data), nil
}

// addFunc queues write without blocking; result, when not nil, receives the
// result of the write, and must have room for it.
func (p *printer) addFunc(write func(io.Writer) error, result chan<- error) {
	n := p.pending.Swap(0)
	select {
	case p.items <- printItem{write: write, dropped: n, result: result}:
		p.queued.Add(1)
	default:
		p.pending.Add(n + 1)
		p.dropped.Add(1)
	}
}

func (p *printer) run() {
	defer close(p.done)
	for {
		var item printItem
		select {
		case item = <-p.items:
		case <-p.stop:
			select {
			case item = <-p.items:
			default:
				if n := p.pending.Swap(0); n > 0 && !p.abandoned.Load() {
					_ = p.call(func(w io.Writer) error { _, err := w.Write(p.gap(n)); return err })
				}
				return
			}
		}
		if p.abandoned.Load() {
			return
		}
		if item.dropped > 0 {
			_ = p.call(func(w io.Writer) error { _, err := w.Write(p.gap(item.dropped)); return err })
		}
		err := p.call(item.write)
		if item.result != nil {
			item.result <- err
		}
		p.written.Add(1)
	}
}

// call runs write on the output. A write that does not return normally is
// reported to failed, with its stack, and is an error.
func (p *printer) call(write func(io.Writer) error) (err error) {
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("output failed: %v", v)
			if p.failed != nil {
				p.failed(fmt.Sprintf("%v\n%s", v, debug.Stack()))
			}
		}
	}()
	return write(p.w)
}

// close writes the queued records, waiting at most timeout, and returns the
// number of records not written: dropped, or still queued when the wait
// ended. Call it once no more records are added.
func (p *printer) close(timeout time.Duration) int64 {
	close(p.stop)
	t := time.NewTimer(timeout)
	defer t.Stop()
	select {
	case <-p.done:
	case <-t.C:
		p.abandoned.Store(true)
	}
	return p.dropped.Load() + p.queued.Load() - p.written.Load()
}
