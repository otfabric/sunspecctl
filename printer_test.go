// SPDX-License-Identifier: MIT

package main

import (
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

// A record that finds the queue full is dropped and counted; the writer
// prints the notice of the gap before the next record queued, and of the
// drops after the last one when the printer closes.
func TestPrinterDropsAndCounts(t *testing.T) {
	for _, asJSON := range []bool{false, true} {
		flagJSON = asJSON
		out := newGatedWriter(func(p string) bool { return p == "a" })
		p := newPrinter(out, 1, stdoutGap, nil)
		p.add([]byte("a"))
		waitClosed(t, out.blocked, "the first record")
		p.add([]byte("b")) // queued
		p.add([]byte("c")) // dropped
		p.add([]byte("d")) // dropped
		close(out.release)
		out.waitFor(t, "ab")
		p.add([]byte("e"))
		out.waitFor(t, "e")
		p.add([]byte("f"))
		out.waitFor(t, "f")
		p.pending.Store(3) // dropped after the last record queued
		p.dropped.Add(3)
		if n := p.close(time.Second); n != 5 {
			t.Errorf("json=%v: not written: %d, want 5", asJSON, n)
		}
		want := "abdropped 2 write events: standard output did not keep up\nef" +
			"dropped 3 write events: standard output did not keep up\n"
		if asJSON {
			want = "ab{\n  \"Event\": \"dropped\",\n  \"Dropped\": 2\n}\nef{\n  \"Event\": \"dropped\",\n  \"Dropped\": 3\n}\n"
		}
		if got := out.String(); got != want {
			t.Errorf("json=%v: got %q\nwant %q", asJSON, got, want)
		}
	}
	flagJSON = false
	if got := string(stderrGap(4)); got != "dropped 4 lines: standard error did not keep up\n" {
		t.Errorf("stderrGap: %q", got)
	}
}

// close waits at most its timeout for a writer that does not return, and
// counts what it leaves unwritten; the writer then writes nothing more.
func TestPrinterCloseIsBounded(t *testing.T) {
	out := newGatedWriter(func(p string) bool { return p == "a" })
	p := newPrinter(out, 4, stderrGap, nil)
	p.add([]byte("a"))
	waitClosed(t, out.blocked, "the first record")
	p.add([]byte("b"))
	p.add([]byte("c"))
	start := time.Now()
	if n := p.close(50 * time.Millisecond); n != 3 {
		t.Errorf("not written: %d, want 3", n)
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("close took %s", d)
	}
	close(out.release)
	<-p.done
	if got := out.String(); got != "a" {
		t.Errorf("written after close gave up: %q", got)
	}
}

// A write that does not return normally is an error, reported to failed when
// there is one, and the printer goes on.
func TestPrinterOutputFailure(t *testing.T) {
	var reported []string
	out := newGatedWriter(func(string) bool { return false })
	p := newPrinter(out, 4, stderrGap, func(v any) { reported = append(reported, v.(string)) })
	result := make(chan error, 1)
	p.addFunc(func(io.Writer) error { panic("broken") }, result)
	if err := <-result; err == nil || err.Error() != "output failed: broken" {
		t.Errorf("result: %v", err)
	}
	p.add([]byte("next"))
	p.close(time.Second)
	if out.String() != "next" || len(reported) != 1 || !strings.HasPrefix(reported[0], "broken\ngoroutine ") {
		t.Errorf("output %q, reported %q", out.String(), reported)
	}

	q := newPrinter(io.Discard, 4, stderrGap, nil)
	q.addFunc(func(io.Writer) error { panic(errors.New("no one to tell")) }, result)
	if err := <-result; err == nil {
		t.Error("a write that did not return normally is no error")
	}
	q.close(time.Second)
}

// serve stops within its bounds while its status waits for standard output.
func TestServeStopsWhileTheStatusWaits(t *testing.T) {
	out := newGatedWriter(func(p string) bool { return strings.HasPrefix(p, "Serving SunSpec") })
	t.Cleanup(func() { close(out.release) })
	s := serveWith(t, out)
	waitClosed(t, out.blocked, "the status")
	s.cancel()
	select {
	case <-s.done:
	case <-time.After(shutdownTimeout + 5*time.Second):
		t.Fatal("serve did not stop while its status waits")
	}
	if s.err != nil {
		t.Errorf("serve returned %v", s.err)
	}
}
