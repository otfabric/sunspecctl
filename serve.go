// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/otfabric/go-modbus"
	"github.com/otfabric/go-sunspec"
	"github.com/otfabric/go-sunspec/devicefile"
	"github.com/otfabric/go-sunspec/registry"
	"github.com/spf13/cobra"
)

// shutdownTimeout bounds how long serve waits for its connections to end.
const shutdownTimeout = 5 * time.Second

// servedDevice is what serve reports about the device it runs. With --json
// it is printed as it is.
type servedDevice struct {
	// URL is the address the device listens on.
	URL string
	// UnitID is the Modbus unit ID it answers.
	UnitID uint8
	// BaseAddress is the register address of the "SunS" marker.
	BaseAddress uint16
	// Models lists the models in chain order.
	Models []servedModel
}

// servedModel is one model of a served device.
type servedModel struct {
	// ID is the SunSpec model ID.
	ID uint16
	// Name is the model's name, or "unknown_<ID>" without a schema.
	Name string
	// StartAddress is the address of the model's ID register.
	StartAddress uint16
	// Length is the number of data registers after the ID and length
	// registers.
	Length uint16
}

// describeServer lists what srv serves.
func describeServer(url string, srv *sunspec.Server) servedDevice {
	d := servedDevice{URL: url, UnitID: srv.UnitID(), BaseAddress: srv.BaseAddress(), Models: []servedModel{}}
	for _, h := range srv.Models() {
		d.Models = append(d.Models, servedModel{ID: h.ID, Name: modelName(h.ID), StartAddress: h.StartAddress, Length: h.Length})
	}
	return d
}

// modelName returns the registry's label for a model ID, as discovery
// reports it, or "unknown_<ID>" for a model without schema.
func modelName(id uint16) string {
	meta := registry.ByID(id)
	if meta == nil {
		return fmt.Sprintf("unknown_%d", id)
	}
	return meta.Label
}

// printServedDevice writes the device's address and model table.
func printServedDevice(out io.Writer, verb string, d servedDevice) {
	_, _ = fmt.Fprintf(out, "%s SunSpec device on %s (unit ID %d, base address %d)\n", verb, d.URL, d.UnitID, d.BaseAddress)
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	_, _ = fmt.Fprintln(w, "ID\tNAME\tSTART\tLENGTH")
	for _, m := range d.Models {
		_, _ = fmt.Fprintf(w, "%d\t%s\t%d\t%d\n", m.ID, m.Name, m.StartAddress, m.Length)
	}
	_ = w.Flush()
}

// writeEvent is what serve prints, with --json, for a client write.
type writeEvent struct {
	// Event is always "write".
	Event string
	// Client is the address of the client that wrote.
	Client string
	// ModelID is the SunSpec ID of the written model.
	ModelID uint16
	// Address is the first register written.
	Address uint16
	// Registers holds the values written.
	Registers []uint16
	// Points holds the written points, decoded.
	Points []sunspec.DecodedPoint
}

// loggedServer serves a device and prints the client writes that took
// effect, with log. Client writes are carried out one at a time, with mu
// held, so that they are queued for printing in the order they took effect;
// serve holds mu while it queues its status, so that no write is printed
// before or inside it. log only queues: no client waits for the output.
// Reads are served without mu.
type loggedServer struct {
	*sunspec.Server
	log func(*sunspec.ServerWrite)
	mu  sync.Mutex
	// pending is what the device's OnWrite hook was given for the write
	// being served; mu is held.
	pending *sunspec.ServerWrite
}

// onWrite is the device's OnWrite hook. The device calls it before the write
// takes effect, which it then may not, so it only keeps the write for
// HandleHoldingRegisters and accepts it.
func (s *loggedServer) onWrite(_ context.Context, w *sunspec.ServerWrite) error {
	s.pending = w
	return nil
}

// HandleHoldingRegisters serves the request as the device does. A write is
// printed once the device returned without an error, that is once it took
// effect; a write the device refused is not printed.
func (s *loggedServer) HandleHoldingRegisters(ctx context.Context, req *modbus.HoldingRegistersRequest) ([]uint16, error) {
	if req == nil || !req.IsWrite {
		return s.Server.HandleHoldingRegisters(ctx, req)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pending = nil
	regs, err := s.Server.HandleHoldingRegisters(ctx, req)
	if err == nil && s.pending != nil {
		s.log(s.pending)
	}
	return regs, err
}

// serveLogger is the go-modbus logger of serve. Warnings and errors (a
// connection refused because every client slot is taken, a failed TLS
// handshake, code the server calls that did not return normally) are printed
// on w, one line each, through termSafe: client addresses and errors come
// from the peer, and a stack is printed on the same line. Debug and info
// entries, which go-modbus writes for every frame, are dropped. serve gives
// it a printer as w, so that no connection waits for standard error.
type serveLogger struct {
	mu sync.Mutex
	w  io.Writer
}

func (l *serveLogger) Debugf(string, ...any)             {}
func (l *serveLogger) Infof(string, ...any)              {}
func (l *serveLogger) Warnf(format string, args ...any)  { l.print(format, args...) }
func (l *serveLogger) Errorf(format string, args ...any) { l.print(format, args...) }

func (l *serveLogger) print(format string, args ...any) {
	line := termSafe(fmt.Sprintf(format, args...))
	l.mu.Lock()
	defer l.mu.Unlock()
	_, _ = fmt.Fprintln(l.w, line)
}

// writeLogger returns an observer that prints client writes to out, one line
// (or, with --json, one document) per write, in one call of out.Write. It is
// safe for concurrent use.
func writeLogger(out io.Writer) func(*sunspec.ServerWrite) {
	var mu sync.Mutex
	return func(w *sunspec.ServerWrite) {
		mu.Lock()
		defer mu.Unlock()
		if flagJSON {
			_ = printJSON(out, writeEvent{
				Event: "write", Client: w.ClientAddr, ModelID: w.ModelID, Address: w.Address, Registers: w.Registers, Points: w.Points,
			})
			return
		}
		parts := make([]string, 0, len(w.Points))
		for _, p := range w.Points {
			val := fmt.Sprintf("%v", p.RawValue)
			switch {
			case !p.Implemented:
				val = "not implemented"
			case p.ScaledValue != nil:
				val = fmt.Sprintf("%g", *p.ScaledValue)
			}
			if p.Implemented && len(p.Symbols) > 0 {
				val += " [" + strings.Join(p.Symbols, ", ") + "]"
			}
			parts = append(parts, termSafe(p.Name+" = "+val))
		}
		_, _ = fmt.Fprintf(out, "write from %s: model %d at %d: %s\n", termSafe(w.ClientAddr), w.ModelID, w.Address, strings.Join(parts, ", "))
	}
}

// stdoutGap is the record of n write events that were not printed.
func stdoutGap(n int64) []byte {
	if flagJSON {
		var b bytes.Buffer
		_ = printJSON(&b, droppedEvent{Event: "dropped", Dropped: n})
		return b.Bytes()
	}
	return fmt.Appendf(nil, "dropped %d write events: standard output did not keep up\n", n)
}

// droppedEvent is what serve prints, with --json, for write events it did
// not print.
type droppedEvent struct {
	// Event is always "dropped".
	Event string
	// Dropped is the number of write events not printed.
	Dropped int64
}

// stderrGap is the line of n lines of standard error that were not printed.
func stderrGap(n int64) []byte {
	return fmt.Appendf(nil, "dropped %d lines: standard error did not keep up\n", n)
}

// loadDeviceFile reads and parses a device file as devicefile.Load does, but
// reads at most maxDeviceFileSize bytes.
func loadDeviceFile(path string) (*devicefile.File, error) {
	data, err := readFileLimited(path, maxDeviceFileSize)
	if err != nil {
		return nil, err
	}
	df, err := devicefile.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return df, nil
}

// checkServeURL refuses every scheme but tcp:// and tcp+tls://. go-modbus
// serves more (rtu:// since v1.34.0, a serial line), but serve gives them
// neither the serial flags nor a device that keeps silent for other unit
// IDs. A URL without a scheme is go-modbus's to refuse, as before.
func checkServeURL(rawURL string) error {
	if scheme, _, ok := strings.Cut(rawURL, "://"); ok && scheme != "tcp" && scheme != "tcp+tls" {
		return fmt.Errorf("--url %s: serve listens on tcp:// or tcp+tls:// only", rawURL)
	}
	return nil
}

// serveCmd returns the command that runs a SunSpec device from a file.
func serveCmd() *cobra.Command {
	var (
		file        string
		baseAddress uint16
		check       bool
	)

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Serve a simulated SunSpec device from a device file",
		Long: `Serve a SunSpec device over Modbus TCP from a JSON device file.

The file lists the device's models with their point values, by SunSpec point
name and in engineering units; see the README for the format. Write one by
hand, start from "sunspecctl template", or copy a real device with
"sunspecctl capture".

The device listens on --url (tcp://host:port, or tcp+tls://host:port with
--tls-cert, --tls-key and --tls-ca) and answers the unit ID and base address
of the file; --unit-id and --base-address override them. The file
is checked completely before the device starts; --check stops there.

Clients can read every register of the device and write the points that
SunSpec defines as writable. Accepted writes are printed, and the warnings
and errors of the Modbus server (a refused connection, a failed TLS
handshake) on standard error. The device runs until it is interrupted
(Ctrl-C) or terminated.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			// serve listens: there is no connection to proxy or bind. The
			// environment variables are ignored here, the flags refused.
			for _, f := range []string{"proxy", "source-addr"} {
				if cmd.Flags().Changed(f) {
					return withExit(exitUsage, fmt.Errorf("--%s does not apply to serve, which listens on --url", f))
				}
			}
			df, err := loadDeviceFile(file)
			if err != nil {
				return withExit(exitInvalidInput, fmt.Errorf("device file: %w", err))
			}
			var unitID *uint8
			if cmd.Flags().Changed("unit-id") {
				unitID = &flagUnitID
			}
			var base *uint16
			if cmd.Flags().Changed("base-address") {
				base = &baseAddress
			}
			out := cmd.OutOrStdout()
			logged := &loggedServer{}
			srv, err := df.Server(&devicefile.ServerOptions{
				UnitID:      unitID,
				BaseAddress: base,
				OnWrite:     logged.onWrite,
			})
			if err != nil {
				return withExit(exitInvalidInput, fmt.Errorf("device file %s: %w", file, err))
			}
			logged.Server = srv
			device := describeServer(flagURL, srv)

			if check {
				if flagJSON {
					return printJSON(out, device)
				}
				w := newOutputWriter(out)
				printServedDevice(w, "Valid", device)
				return w.result()
			}

			// serve listens on TCP only: refuse the other schemes go-modbus
			// serves before anything is opened (see checkServeURL).
			if err := checkServeURL(flagURL); err != nil {
				return withExit(exitInvalidInput, fmt.Errorf("serve: %w", err))
			}
			// loadTLS sets the exit code, as for the client commands: 2 for
			// a missing flag, 3 for a file that cannot be used.
			cert, clientCAs, err := loadTLS(flagURL)
			if err != nil {
				return fmt.Errorf("serve: %w", err)
			}
			// Standard output and standard error are written by printers of
			// their own, which drop what does not fit in their queue and say
			// so; when serve ends, it waits for each a bounded time, and names
			// the write events that were not printed.
			stderr := newPrinter(cmd.ErrOrStderr(), printQueueSize, stderrGap, nil)
			stdout := newPrinter(out, printQueueSize, stdoutGap, func(v any) {
				_, _ = fmt.Fprintln(stderr, termSafe(fmt.Sprintf("printing to standard output failed: %v", v)))
			})
			defer func() {
				if n := stdout.close(printDrainTimeout); n > 0 {
					_, _ = fmt.Fprintf(stderr, "%d write events not printed: standard output did not keep up\n", n)
				}
				stderr.close(printDrainTimeout)
			}()
			logged.log = writeLogger(stdout)
			server, err := modbus.NewServer(&modbus.ServerConfig{
				URL:           flagURL,
				Logger:        &serveLogger{w: stderr},
				TLSServerCert: cert,
				TLSClientCAs:  clientCAs,
			}, logged)
			if err != nil {
				return fmt.Errorf("serve: %w", err)
			}
			// A client write that arrives before the status is queued waits
			// for it, and is printed after it.
			logged.mu.Lock()
			if err = server.Start(); err != nil {
				logged.mu.Unlock()
				return withExit(exitTransport, fmt.Errorf("serve: listen on %s: %w", flagURL, err))
			}
			status := make(chan error, 1)
			stdout.addFunc(func(out io.Writer) error {
				if flagJSON {
					return printJSON(out, device)
				}
				w := newOutputWriter(out)
				printServedDevice(w, "Serving", device)
				return w.result()
			}, status)
			logged.mu.Unlock()

			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			select {
			case err := <-status:
				if err != nil {
					_ = server.Stop()
					return err
				}
				<-ctx.Done()
			case <-ctx.Done():
			}

			_, _ = fmt.Fprintln(stderr, "shutting down")
			sctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
			defer cancel()
			if err := server.Shutdown(sctx); err != nil {
				return fmt.Errorf("serve: shutdown: %w", err)
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&file, "file", "f", "", "Device file to serve (required)")
	cmd.Flags().Uint16Var(&baseAddress, "base-address", devicefile.DefaultBaseAddress, "Register address of the SunSpec marker (overrides the file)")
	cmd.Flags().BoolVar(&check, "check", false, "Validate the device file, print the layout and exit")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}
