# sunspecctl Releases

## v0.14.8

**Date:** 2027-01-02
**Previous release:** v0.14.7

Patch release: built on go-modbus v1.35.4. No command or flag is added or changed.

### Changed

- **Built on go-modbus v1.35.4 (was v1.35.2)** (go-modbus RELEASE.md, v1.35.3..v1.35.4). v1.35.4 changes only the `rtu://` server, and `serve` accepts `tcp://` and `tcp+tls://` only, so sunspecctl behaves as before.

---

## v0.14.7

**Date:** 2027-01-01
**Previous release:** v0.14.6

Patch release: built on go-modbus v1.35.2. No command or flag is added or changed.

### Changed

- **Built on go-modbus v1.35.2 (was v1.35.0)** (go-modbus RELEASE.md, v1.35.1..v1.35.2). v1.35.2 fixes one case of `Client.Close`: a request whose response had arrived while `Close` was waiting for it could fail with `modbus.ErrClientNotOpen`; it now returns its response. It also stops formatting debug log entries that nobody receives.

---

## v0.14.6

**Date:** 2026-12-23
**Previous release:** v0.14.5

Patch release: built on go-sunspec v0.21.0. No command or flag is added or changed.

### Changed

- **Built on go-sunspec v0.21.0 (was v0.20.0)** (go-sunspec RELEASE.md, v0.21.0). Detection, models, reading and writing are unchanged. `serve` answers a write or read with exception 6 (server device busy) when 10 of its decisions are already running; its own decisions return at once, so this is not expected in use. go-sunspec's events come on two queues; sunspecctl uses none of them.
- The repository follows otfabric/engineering policy 1.11 (was 1.9).

---
## v0.14.4

**Date:** 2026-12-12
**Previous release:** v0.14.3

Patch release: built on go-sunspec v0.20.0. No command or flag is added or changed. Nothing changes on the wire, and the output of every command is unchanged.

### Changed

- **Built on go-sunspec v0.20.0 (was v0.16.0)** (go-sunspec RELEASE.md, v0.17.0..v0.20.0). In these releases go-sunspec's code changed only in documentation: decoding, discovery, the models and the device file are the same, so `detect`, `models`, `read`, `poll`, `write`, `capture` and `template` print what they printed before. Each release moved go-sunspec's go-modbus requirement (up to v1.35.0); sunspecctl already requires go-modbus v1.35.0 itself, so the behaviour changes these releases list under Breaking were already in effect and are described in sunspecctl's notes of v0.14.0 to v0.14.3. `serve` builds its go-modbus server itself and does not use go-sunspec's `Serve`, so the framings `Serve` accepts since go-sunspec v0.19.0 do not reach it; it still listens on `tcp://` and `tcp+tls://` only and refuses every other scheme with exit code 3.
- The README states the requirement.

---

## v0.14.3

**Date:** 2026-12-12
**Previous release:** v0.14.2

Patch release: built on go-modbus v1.35.0. No command or flag is added or changed. Nothing changes on the wire.

### Changed

- **Built on go-modbus v1.35.0 (was v1.34.1)** (go-modbus RELEASE.md, v1.35.0). The client is unchanged in that release, so the client commands behave as before. go-modbus's server now also serves `udp://`, `ascii://`, `rtuovertcp://`, `rtuoverudp://` and `asciiovertcp://`; `serve` already refuses every scheme but `tcp://` and `tcp+tls://` itself (since v0.14.2), before it opens anything, with exit code 3, so none of them is served and the changes to go-modbus's `rtu://` server do not reach it. `serve` on `tcp://` and `tcp+tls://` is unchanged.
- README states the requirement; [docs/exitcodes.md](docs/exitcodes.md) names the schemes `serve` refuses.

### Tests

- `TestServeListenErrors` also covers `rtuoverudp://` and `asciiovertcp://`: refused with exit code 3 and no output.

---

## v0.14.2

**Date:** 2026-12-12
**Previous release:** v0.14.1

Patch release: built on go-modbus v1.34.1, with `serve` kept on TCP. No command or flag is added or changed. Nothing changes on the wire.

### Changed

- **Built on go-modbus v1.34.1 (was v1.32.0)** (go-modbus RELEASE.md, v1.33.0..v1.34.1). For the tool this means:
  - go-modbus v1.34.0 serves `rtu://` (one slave on a serial line). `serve` passes `--url` to go-modbus, so without a check of its own it would have started serving a serial port at go-modbus's default line settings, ignoring `--baud`, `--data-bits`, `--parity` and `--stop-bits`, and answering requests for other unit IDs with exception 0x0B, which a slave on a shared line must not do. `serve` now refuses every scheme but `tcp://` and `tcp+tls://` itself, before it opens anything, with `serve: --url <url>: serve listens on tcp:// or tcp+tls:// only` and exit code 3 (invalid input), the exit code go-modbus's refusal of the scheme gave before; this also covers the server schemes later go-modbus releases add. A URL without a scheme is refused by go-modbus, as before.
  - Client commands set `DialTimeout` to 5 s, below the 10-minute cap of v1.33.0, and no `RetryPolicy`, so the bound on concurrent `ShouldRetry` calls does not apply. Their `Logger` is `NopLogger` and they set no `ClientConnectionMetrics`, `TLSHandshakeMetrics` or `ResponseAnomalyMetrics`, so the client's separate capacity for security reports (v1.34.0) does not change a command.
  - `serve` sets no `TLSHandshakeTimeout` and no metrics. Its `Logger` writes go-modbus's warnings to standard error: the warning of a refused connection or a failed accept is now written by a goroutine of its own, and the line that counts dropped log entries reads "N log entries of the accept loop … were not written" (v1.34.0).
- README states the requirement; [docs/exitcodes.md](docs/exitcodes.md) lists the `serve` URLs refused with exit code 3.

### Tests

- `TestServeListenErrors`: `serve --url rtu:///dev/null`, `udp://`, `ascii://`, `rtuovertcp://` and an unknown scheme fail with the message above and exit code 3 and write nothing; a URL without a scheme is still refused with exit code 3. Built on go-modbus v1.34.1 without the check, the `rtu://` case fails: `serve` tried to open the port.

---

## v0.14.1

**Date:** 2026-12-12
**Previous release:** v0.14.0

No command or flag is added or changed.

### Changed

- Built on go-serial v0.7.0 (was v0.5.0) (go-serial RELEASE.md, v0.6.0 and v0.7.0). This reaches the serial Modbus transports (RTU, ASCII), through go-modbus. Both go-serial releases are additive and go-modbus opens the port with go-serial's defaults (no flow control), so a serial link behaves as before. On Linux, opening the port also reads the driver's error counters once (`TIOCGICOUNT`), ignoring a port that keeps none.

---

## v0.14.0

**Date:** 2026-12-05
**Previous release:** v0.13.1

Minor release: `--timeout` is capped at 10 minutes, as go-modbus v1.32.0 caps a client's `Timeout`. Nothing changes on the wire.

### Breaking

- **`--timeout` above 10m is a usage error.** Before: `--timeout` took any positive duration. Now: a value above 10m (go-modbus `MaxTimeout`) fails before any I/O with `invalid --timeout <value>: use at most 10m0s` and exit code 2 (usage); 10m itself is accepted. Without this check go-modbus v1.32.0 would refuse the client's configuration when the command creates its client. Who notices: anyone who passes `--timeout` above 10 minutes, on any client command (`serve` does not use it).

### Changed

- **Built on go-modbus v1.32.0 (was v1.31.0)** (go-modbus RELEASE.md, v1.32.0). Apart from the cap above, the tool's behaviour is unchanged:
  - Client commands set no `RetryPolicy`, so the bounded retry decision, the end of retries after an unknown outcome and the new default of `MaxAttempts` do not apply. Their `Logger` is go-modbus's `NopLogger` and they set no `ClientConnectionMetrics`, so the wait of `Close` for the client's delivery lanes does not lengthen a command.
  - `serve` sets no `AllowClient`, `Authorizer`, `ConnectionAuthorizer` or `ConfigureTLS`, so the bounded decision hooks and the refusal of a TLS `Rand` do not apply; it stops its server from the command's goroutine, not from a callback.
- README and [docs/exitcodes.md](docs/exitcodes.md) state the cap.

### Tests

- `TestClientConfig_TimeoutCap`: `--timeout 10m` is accepted and passes go-modbus's `ValidateConfig`; `10m0.001s` is a usage error. It fails at v0.13.1, which accepted any positive value.
- `TestHostileFlagValues`: two rows for `--timeout` above 10m (`read`, `poll`), refused before any I/O with exit code 2.

---

## v0.13.1

**Date:** 2026-12-05
**Previous release:** v0.13.0

No command or flag is added or changed. Nothing changes on the wire.

### Changed

- Built on go-modbus v1.31.0 (was v1.28.0) (go-modbus RELEASE.md, v1.29.0..v1.31.0). sunspecctl's code is unchanged and its tests pass with the race detector.
  - Client commands: they close their client after their requests have returned, so the bounded drain of `Close` (v1.31.0) does not lengthen them. The `--source-addr` and `--proxy` connections honour their deadlines, so the request timeouts and their exit codes are unchanged.
  - `serve`: its shutdown gives the Modbus server 5 s, within the new default `ServerConfig.StopTimeout` of 10 s (v1.31.0), so its bound is unchanged.

---

## v0.13.0

**Date:** 2026-12-04
**Previous release:** v0.12.0

`serve` prints the client writes and the Modbus server's warnings on goroutines of its own, so that a standard output or standard error that does not keep up no longer holds up the clients. No command or flag is added or changed. Built on go-sunspec v0.16.0 and go-modbus v1.28.0, as before.

### Breaking

- **`serve` drops write events that standard output does not take in time.** Up to 1024 write events wait for standard output; one beyond that is dropped, and `dropped <n> write events: standard output did not keep up` (with `--json` the document `{"Event": "dropped", "Dropped": <n>}`) is printed before the next one. Before, a client write held a lock shared by every client while it was printed, so one write waiting for standard output stopped the writes of every client, and their connections kept their slots. The order of the printed writes is still the order in which they took effect.
- **`serve`: standard error is written the same way.** Up to 1024 lines wait for it; a line beyond that is dropped, and `dropped <n> lines: standard error did not keep up` is printed before the next one. When `serve` stops it waits at most 2 s for each output, and standard error names the write events that were not printed (`<n> write events not printed: standard output did not keep up`).
- **`serve`: a standard output that fails no longer fails the client's write.** A write of standard output that does not return normally is reported on standard error (`printing to standard output failed: …`, with its stack, on one line), and the client's write, which has taken effect, is answered normally. Before, the client got exception 4 (server device failure) for a write the device had stored. A write that arrives while the layout is printed is answered at once, and printed after the layout.

### Documentation

- README.md and docs/json-output.md: the queues, the dropped events and the `dropped` document.

### Tests

- `TestC01BlockingStandardOutput`: client A's write event waits on standard output; client B's write and read are answered within 3 s, and once `serve` is told to stop it returns within its bounds and names the write events not printed. Against v0.12.0 it fails: client B's write waits for client A's write event to be printed. `TestServeStopsWhileTheStatusWaits`, `TestServeReportsOutputFailure`, `TestPrinterDropsAndCounts`, `TestPrinterCloseIsBounded`, `TestPrinterOutputFailure`. `TestServeWriteDuringStatus` now requires the write to be answered while the layout waits.

---

## v0.12.0

**Date:** 2026-12-04
**Previous release:** v0.11.0

No command or flag is added or changed. Built on go-sunspec v0.16.0 and go-modbus v1.28.0, which fix three go-modbus server advisories that reach `serve`. Two behaviours of `serve` on standard error and with TLS change; they are listed under Breaking.

### Breaking

- **`serve`: refused connections are reported on standard error after the fact.** A connection refused at the limit of 10 clients is printed just after it was refused, by a goroutine of the Modbus server, not before by the loop that accepts connections. A tool that reads standard error sees the same line, possibly after lines that follow it in time. While standard error is slow, at most 64 such lines wait; the others are counted, and their number is printed instead ("N log entries of the accept loop were dropped while the logger was busy"). This follows go-modbus v1.26.0.
- **`serve` on `tcp+tls://`: one client host handshakes at a time.** A burst of connections from one host is still admitted, but their TLS handshakes run one at a time. With all 10 slots taken, a connection from a host that already has a handshake in progress is refused. A connection from another host can take the place of a waiting one. This follows go-modbus v1.28.0 (`MaxPendingPerHost`, default 1 with 10 clients); `serve` does not set it.

### Changed

- **Built on go-sunspec v0.16.0 (was v0.14.0) and go-modbus v1.28.0 (was v1.25.0).** See go-sunspec RELEASE.md v0.15.0..v0.16.0 and go-modbus RELEASE.md v1.26.0..v1.28.0.
  - **Advisories.** `serve` runs a go-modbus server, which every go-modbus version below v1.28.0 exposes to three advisories:
    - [GHSA-6g9q-q7c5-h7j7](https://github.com/otfabric/go-modbus/security/advisories/GHSA-6g9q-q7c5-h7j7): on `tcp+tls`, client slots can be held by connections that never finish the handshake;
    - [GHSA-9552-vg26-g32x](https://github.com/otfabric/go-modbus/security/advisories/GHSA-9552-vg26-g32x): refusal log lines on the accept loop let a peer stop new admissions. `serve` logs refusals on standard error, so this reached it;
    - [GHSA-842x-6v6x-m38p](https://github.com/otfabric/go-modbus/security/advisories/GHSA-842x-6v6x-m38p): on `tcp+tls`, goroutines of evicted handshakes are kept without bound.

    Upgrade if you run `serve` where untrusted clients can reach it.
  - **go-sunspec.**
    - v0.16.0 makes the device's `OnEvent` asynchronous. `serve` sets no `OnEvent`, only `OnWrite`, so the write lines are printed as before.
    - v0.15.0 bounds `Update` retries. `serve` sets no `MaxPendingDecisions` and does not update models while it serves.
  - **Client commands.** They read with FC 03 and 04 only, as before, and nothing changes on the wire. go-modbus's `Client.Close` now returns after `--timeout` when a connection does not close, which only bounds the end of a command.

### Tests

- `TestServeReportsRefusedConnection` waits for the warning of the refused connection before it stops `serve`, since go-modbus now writes it after the refusal.

---

## v0.11.0

**Date:** 2026-11-30
**Previous release:** v0.10.0

No command or flag is added or changed. One behaviour of `serve` changes; it is listed under Breaking.

### Breaking

- `serve`: **a client write whose client disconnects while the device decides it is stored and printed again, as up to v0.9.3.** When the client of a write (FC 06 or 16) closes its connection in the instant between the server reading the request and the device accepting it, the write now takes effect in the served registers, and `serve` prints it on standard output (a `write from <client>: …` line, or with `--json` a write event, docs/json-output.md § Write event), although no client receives the answer. With v0.10.0 such a write was refused with exception 4, left the registers unchanged and was not printed. This follows go-sunspec v0.14.0, where a client that leaves no longer ends a write decision (go-sunspec RELEASE.md, v0.14.0, Breaking). A write whose request is cancelled because `serve` is stopping (interrupt or `SIGTERM`) is still refused and not printed, also when its client had left first. A tool that reads these lines to follow the served registers sees every write that took effect, as before; one that counted only writes a client was answered for can now see a write no client was answered for.

### Changed

- Built on go-sunspec v0.14.0 (was v0.13.0) and go-modbus v1.25.0 (was v1.24.0) (go-sunspec RELEASE.md, v0.14.0; go-modbus RELEASE.md, v1.24.1..v1.25.0). Apart from the change above:
  - `serve` reads none of the new keys (`ConnectionID`, `RequestSeq` on go-sunspec's `ServerWrite`, `ServerRead` and `ServerEvent`, and on go-modbus's request structs); the `write` output has the same fields as before.
  - `serve` sets no `OnRead`, `OnEvent`, authorizer or `CloseConnection`, so the rest of the go-modbus and go-sunspec changes do not reach it.
  - The client commands read with FC 03 and 04 only and never write; go-modbus v1.25.0 does not change the client. Nothing changes on the wire.

---

## v0.10.0

**Date:** 2026-11-30
**Previous release:** v0.9.3

No command or flag is added or changed. `models --json` has one more field.

### Added

- `models --json`: the discovery document has `Anomalies`, go-sunspec's typed form of `Warnings`: null when there is nothing to note, otherwise one entry per model without a schema and one when the chain was cut off before its end marker, each with `Kind` (1 no schema, 2 chain cut off), `ModelIndex`, `ModelID` and `Address` (docs/json-output.md). No existing field changes. A consumer that refuses unknown fields must accept it.

### Changed

- Built on go-sunspec v0.13.0 (was v0.12.2) and go-modbus v1.24.0 (was v1.23.0) (go-sunspec RELEASE.md, v0.12.3..v0.13.0; go-modbus RELEASE.md, v1.24.0). For the tool this means:
  - `serve`: a client write whose request was cancelled while the device decided it (the client disconnected in that instant, or the server was being stopped) is no longer stored: the client is answered with exception 4 if it is still connected, and the write is not printed. Up to v0.9.3 it was stored and printed. A write the client sent and then left before the device looked at it is stored and printed as before.
  - `serve`: when the server stops (interrupt or `SIGTERM`), requests a client already sent but the server had not yet started handling are no longer handled. Requests already being handled are answered as before.
  - `serve` sets none of the new decision points or observations of go-sunspec (`ServerOptions.OnRead`, `OnEvent`) or go-modbus (`ConfigureTLS`, `Server.CloseConnection`, `MetricsExtensions`), and no request or connection authorizer.
  - The client commands read with FC 03 and 04 only and never write, so the new write decision point of go-sunspec (`Device.WriteOptions`) and the client-side TLS hook of go-modbus do not apply to them. Nothing changes on the wire.
- The Release workflow uses the shared `go-binary-release.yml` at v3.9.0 (was v3.8.0), which refuses release notes marked as a draft.

### Tests

- `TestModels` checks `Anomalies` in `models --json` for a device with a vendor model.

---

## v0.9.3

**Date:** 2026-11-23
**Previous release:** v0.9.2

No command or flag is added or changed.

### Changed

- Built on go-modbus v1.23.0 (was v1.17.0) (go-modbus RELEASE.md, v1.18.0..v1.23.0). The client commands read with FC 03 and 04 only, so none of the client changes of go-modbus v1.20.0 (FC 08, 12, 20, 43, `ProbeFunction`) applies to them. `serve` gets the server changes of go-modbus v1.20.0 and v1.21.0: a request PDU whose length disagrees with its function code is answered with exception 3 and the connection then closed (it was closed without an answer), and the warning printed on stderr when the server closes such a connection now names the function code and the reason; a request whose function code has the exception bit set (`0x80`..`0xFF`) is not answered and the connection is kept (it was answered with exception 1); on `tcp+tls://`, a Modbus Role extension with bytes after its UTF8String is invalid and the client is served with no role (`serve` does not use roles). go-modbus v1.23.0 changes nothing for sunspecctl: its RTU fix concerns FC 43/14 and FC 08 responses, which the client commands do not request, and `serve` sets none of its new opt-in server settings (go-modbus RELEASE.md, v1.23.0). go-sunspec stays at v0.12.2.

---

## v0.9.2

**Date:** 2026-11-16
**Previous release:** v0.9.1

No command or flag is added or changed.

### Changed

- Built on go-modbus v1.17.0 (was v1.16.2) and go-sunspec v0.12.2 (was v0.12.1) (go-modbus RELEASE.md, v1.17.0; go-sunspec RELEASE.md, v0.12.2).

---

## v0.9.1

**Date:** 2026-11-16
**Previous release:** v0.9.0

No command or flag is added or changed.

### Changed

- Built on go-modbus v1.16.2 (was v1.16.1), go-serial v0.5.0 (was v0.4.1) and go-sunspec v0.12.1 (was v0.12.0) (go-modbus RELEASE.md, v1.16.2; go-serial RELEASE.md, v0.5.0; go-sunspec RELEASE.md, v0.12.1).

---

## v0.9.0

**Date:** 2026-11-15
**Previous release:** v0.8.1

No command or flag is added or changed. Two exit codes change; no flag restores the old ones.

### Breaking

- `read` and `poll`: when the device answers discovery and then not one model can be read, the command fails with the first error and its exit code, as `read-model` and `poll-model` do: 5 when `--timeout` passed, 4 when the connection was lost, 6 when the device answers every read with a Modbus exception. A script now sees `Error: read: <error>` on stderr, no models on stdout (with `--json` no document), and `poll` stops after that round. Before, `read` printed every model without values, each with its error in `Warnings`, wrote `warning: partial read: <error>` on stderr and exited 0, and `poll` printed such rounds until `--count` was reached or it was interrupted. When at least one model can be read, nothing changes: the others carry their error, stderr has the warning, the exit code is 0 and `poll` goes on. A script that took exit 0 with that warning to mean "nothing read" checks the exit code instead, for example `sunspecctl read --json > out.json || …`. A script that needs the old handling treats 4, 5 and 6 from `read` and `poll` as it treated that warning; there is no flag for the old exit code.
- `serve`: a `tcp+tls://` URL without `--tls-cert`, `--tls-key` or `--tls-ca` exits 2 (usage, missing argument), as the client commands do; the message is unchanged. Before, `serve` exited 3 (invalid input). A TLS file that cannot be read or used (a missing file, the key of another certificate, a CA file without certificates) is still 3. A script that tested `serve` for 3 to catch the missing flags tests for 2 now; there is no flag for the old exit code.

### Changed

- `docs/exitcodes.md`, `docs/json-output.md` and the README describe both.

---

## v0.8.1

**Date:** 2026-11-15
**Previous release:** v0.8.0

No command or flag is added or changed.

### Fixed

- `serve` prints a client write once it has taken effect, as the README and `docs/json-output.md` say, in text and with `--json`. From v0.7.6 to v0.8.0 a write was printed before the simulated device stored it: a write that another client's write to the same model overtook was printed, although it was answered with exception 4 (server device failure) and changed nothing. Client writes are now carried out one at a time, also those of different clients, and printed in the order they took effect, so the last write printed for a point is the value the device holds. The exception 4 that v0.7.6 describes for an overtaken write no longer occurs.
- `serve` prints its layout whole before the first write event: the table, or with `--json` the Served device document, which is the first document on stdout. A client write that arrived while the layout was being printed could appear inside the table, or before the document; it now waits until the layout is printed.
- `serve` prints the warnings and errors of the Modbus server on stderr, one line each, escaped for the terminal: a connection refused because 10 clients are connected (a connection on which no request arrives for 120 seconds is closed), a failed TLS handshake, code the server calls that did not return normally, with its stack on the same line. The v0.7.6 note that such code "is logged with its stack" held for go-modbus but not for `serve`, which gave go-modbus a logger that discards everything: from v0.7.6 to v0.8.0 such a request was answered with exception 4 and nothing was printed. Requests that are served print nothing on stderr, as before.

---

## v0.8.0

**Date:** 2026-11-15
**Previous release:** v0.7.8

No command or flag is added or changed. `serve` refuses some device files it accepted before; files written by `capture` and `template` are unaffected.

### Changed

- Built on go-sunspec v0.12.0 (was v0.11.1) (go-sunspec RELEASE.md, v0.12.0). For the tool this means:
  - `serve`: a device file with a member given twice (`{"id": 1, "id": 2}`), a member name in another case (`"ID"` for `"id"`) or a nested group named twice in one `groups` object is refused, with the line and column. Before, the last member was taken and names matched regardless of case. Give each member once, with its exact name, and list all instances of a nested group under one key.
  - `serve`: a floating-point value that its scale factor would carry beyond the float range is refused when the file is loaded. Before, it was served as infinity.
  - `serve`: a point value given as a list of more than 65535 entries is refused when the file is loaded; no point has that many registers.
  - `capture`: a model with a string point that is not valid UTF-8 is written as `registers`, so the served copy reads the same as the device. Before, such a string was written as a point value that did not read back the same.
  - `capture`: a model the device reports without data registers is written as `"registers": []`, which `serve` refuses as a model that does not match its layout. Before, the model was written without values and served at its schema's length.
- README: the device-file rules name members given twice or in another case.

---

## v0.7.8

**Date:** 2026-11-15
**Previous release:** v0.7.7

No command or flag is added or changed. v0.7.7 was released from the same commit as v0.7.6 and has the same content; it has no section of its own.

### Changed

- Built on go-sunspec v0.11.1 (was v0.11.0), go-modbus v1.16.1 (was v1.16.0) and go-serial v0.4.1 (was v0.4.0): on Windows a serial write that times out returns an error together with the bytes written, where it returned a short count without one; on Linux, macOS and the BSDs a port path that is not a character device is refused when it is opened; reads wait correctly on OpenBSD (go-serial RELEASE.md, v0.4.1). This reaches the commands that use a serial line.

---

## v0.7.6

**Date:** 2026-11-14
**Previous release:** v0.7.5

No command or flag is added or changed.

### Changed

- Built on go-sunspec v0.11.0 (was v0.10.5) and go-modbus v1.16.0 (was v1.15.3) (go-sunspec RELEASE.md, v0.11.0; go-modbus RELEASE.md, v1.16.0). For the tool this means:
  - `serve`: a client write is logged without the simulated device being locked, so reads of other clients are answered meanwhile. A write that another write to the same model overtook while it was being logged is answered with exception 4 (server device failure) and changes nothing; the client may send it again.
  - `serve`: a device file with a nested group its model's schema does not have at that place, or with more than 65535 group instances in one model, is refused when it is loaded, with an error that names the place. The encoder refused such a file before, after converting all of it.
  - `serve`: code the Modbus server calls that does not return normally is logged with its stack and handled as an error of that request.

---

## v0.7.5

**Date:** 2026-11-14
**Previous release:** v0.7.4

No change to the command.

### Changed

- Built on go-modbus v1.15.3 (was v1.15.2) and go-sunspec v0.10.5 (was v0.10.4). In go-modbus v1.15.3, after a failed `Accept` the server waits before it tries again, a metrics hook that does not return normally is contained, an RTU request longer than a frame is refused before it is sent, and a request whose context ends while the deadline is set is not sent (go-modbus RELEASE.md, v1.15.3); the go-sunspec library code is unchanged. The previous release named go-modbus v1.15.2 for these changes; v1.15.2 was tagged without them (it holds go-serial v0.4.0 only), so they arrive with this release.

---

## v0.7.4

**Date:** 2026-11-14
**Previous release:** v0.7.3

No change to the command.

### Changed

- Built on go-modbus v1.15.2 (was v1.15.1) and go-sunspec v0.10.4 (was v0.10.3): go-modbus v1.15.2 backs off after a failed `Accept`, contains a metrics hook that does not return normally, refuses an RTU request longer than a frame before sending it, and does not send a request whose context ended while the deadline was set (go-modbus RELEASE.md, v1.15.2); the go-sunspec library code is unchanged.

---

## v0.7.3

**Date:** 2026-11-14
**Previous release:** v0.7.2

No change to commands or output.

### Changed

- Built on go-sunspec v0.10.3 (was v0.10.2). Its library code is the same; it is built on go-modbus v1.15.1.
- CI: otfabric/engineering policy 1.6, the shared workflows v3.8.0, and one pull request workflow with a single required check.

---

## v0.7.2

**Date:** 2026-11-13
**Previous release:** v0.7.1

### Changed

- Built on go-modbus v1.15.1 and go-sunspec v0.10.2 (was go-modbus v1.14.5 and go-sunspec v0.10.1). go-sunspec is a dependency bump only.
- `rtu://` and `ascii://`: after a timeout or an answer that does not match its request, the client discards the line until it is quiet, so the next request does not receive a late answer to an earlier one.
- `rtuovertcp://`, `asciiovertcp://` and `rtuoverudp://`: the client closes and redials the connection after a request error or a mismatched answer. Expect more reconnects behind gateways where units often time out.
- `serve` on `tcp+tls://`: when all 10 client slots are taken, a new connection replaces the oldest connection still in its TLS handshake instead of being refused; connections that completed the handshake are kept. A client must complete the TLS handshake within 10 s (was 30 s).

---

## v0.7.1

**Date:** 2026-11-13
**Previous release:** v0.7.0

### Changed

- Built on go-sunspec v0.10.1, go-modbus v1.14.5 and go-serial v0.3.0 (was go-sunspec v0.10.0, go-modbus v1.14.2, go-serial v0.2.1): go-serial rejects out-of-range serial parameters instead of truncating them. No other change.

---

## v0.7.0

**Date:** 2026-11-09
**Previous release:** v0.6.1

### Summary

Two flags on every command that connects to a device set how the connection is opened: `--proxy` reaches a plant network through a SOCKS5 proxy such as an SSH jump host, and `--source-addr` picks the local interface. Built on go-modbus v1.14.2, whose `Config.Dialer` opens the connections of every network transport.

### Added

- `--proxy socks5://host:port` (`SUNSPECCTL_PROXY`): connect through a SOCKS5 proxy (RFC 1928 CONNECT, no authentication); `socks5h://` sends host names to the proxy. For `tcp://`, `tcp+tls://` (the TLS handshake runs through the proxy and is verified against the host of `--url`), `rtuovertcp://` and `asciiovertcp://`. With `udp://` or `rtuoverudp://` it is a usage error (exit 2): SOCKS5 UDP ASSOCIATE is not implemented. Proxy credentials, other schemes, a missing port or a path are usage errors. A refusal by the proxy is a connection failure (exit 4) naming the proxy and its reply.
- `--source-addr <ip>` (`SUNSPECCTL_SOURCE_ADDR`): connect from that local IP address, over TCP and UDP; with `--proxy`, the connection to the proxy.
- Both on `detect`, `models`, `read`, `read-model`, `read-point`, `poll`, `poll-model`, `poll-point` and `capture`. Either flag with `rtu://` or `ascii://`, or on `serve`, is a usage error; `serve` ignores the environment variables.

### Changed

- Built on go-modbus v1.14.2 (was v1.13.1): `Config.Dialer`; a failed connect no longer repeats `dial tcp <addr>:` in its message (exit codes unchanged). `version` lists `go-modbus 1.14.2`.
- `make build` marks the commit `-dirty` when the working tree has changes, as `go build` does; release builds are unchanged.

### Tests

- `internal/netdial`: flag validation, source address binding over TCP and UDP, SOCKS5 CONNECT for IPv4, IPv6 and host names (`socks5` and `socks5h`), every reply and handshake failure, a silent proxy against the deadline, cancel. `internal/socks5test` is the scripted test proxy. Both are at 100 % coverage.
- Every client command through the test proxy to a fake SunSpec device, `socks5h` name forwarding, `tcp+tls` through the proxy (and a URL host the certificate does not hold failing the handshake), a refusing and a silent proxy, `--source-addr` on TCP, UDP and RTU over UDP, the environment variables, and every invalid value and transport mismatch as a usage error on every client command, with nothing sent.

---

## v0.6.1

**Date:** 2026-11-08
**Previous release:** v0.6.0

### Changed

- Built on go-modbus v1.13.1 (was v1.11.1). v1.12.0 to v1.13.1 change only go-modbus's bundled `modbus-cli` (organisation exit codes, the one-line `version` and `version --json`, shell completion); the library code sunspecctl uses is the same, so sunspecctl behaves as before. `version` lists `go-modbus 1.13.1`.
- Release binaries are built with the latest Go 1.26 patch release (otfabric/.github release workflow v3.6.0); they were built with the exact Go version in `go.mod` (1.26.0).

---

## v0.6.0

**Date:** 2026-11-07
**Previous release:** v0.5.1

### Added

- Shell completion completes flag values: `--parity`, `--data-bits`, `--stop-bits`, `--baud`, the URL schemes of `--url`, the model IDs with a known schema for `--id` and `--model` (with their names), the point names of the chosen model for `--point`, JSON files for `serve --file`, PEM files for `--tls-ca`, `--tls-cert` and `--tls-key`; numbers and durations no longer complete file names. The bash script is cobra's V2 script, with descriptions.

### Changed

- **Breaking for scripts that read `version`:** `version` prints one line, `sunspecctl 0.6.0 (tag v0.6.0, commit <sha>, built <date>, go-modbus 1.11.1, go-serial 0.2.1, go-sunspec 0.10.0, go1.26.10, linux/amd64)`, with the OT Fabric libraries it is built with,, instead of a `tag:`, `commit:` and `built:` block; the version has no leading `v`. `version --json` (and `--json version`, `SUNSPECCTL_FORMAT=json`) prints one line with the keys `name`, `version`, `tag`, `commit`, `built`, `libraries`, `go`, `platform`, always present and in this order; `buildDate` is now `built`. A development build reports `dev` and the commit from the Go VCS stamp (`-dirty` for a modified tree); `go install …@vX.Y.Z` reports that version.
- `make build` stamps a version and tag only when HEAD is a tag (a build off a tag reports `dev`), and the full commit SHA.

---

## v0.5.1

**Date:** 2026-11-06
**Previous release:** v0.5.0

### Changed

- Built on go-sunspec v0.10.0, which adds `Device.WritePoint` to the library. The commands do not use it: the client commands still read only. No other change.

---

## v0.5.0

**Date:** 2026-11-05
**Previous release:** v0.4.4

### Security

- Text output and error messages escape control characters, escape sequences, bidirectional overrides and invalid UTF-8 in device data (shown as `\x1b`, `\n`, `\u202e`, `\xff`), so a device can no longer clear the screen, set the window title or forge output lines. `serve`'s write log is escaped too. JSON output is unchanged.
- `capture -o` and `template -o` write the file with mode 0600 through a temporary file and a rename, so the old file is kept if writing fails, and refuse a symbolic link or a non-regular file such as a directory or `/dev/null` (exit 10). `-o /dev/stdout` no longer works: leave out `-o` instead.
- `serve --file` reads at most 16 MiB, and `--tls-cert`, `--tls-key` and `--tls-ca` at most 4 MiB each; a larger file is exit 3 "file too large".

### Fixed

- Ctrl-C or SIGTERM during discovery stops `poll`, `poll-model` and `poll-point` at once (exit 0), instead of after `--timeout`.
- Text output that cannot be written exits 10 instead of 0, and `poll*` stops instead of polling on. JSON output already did this.
- Usage errors (exit 2): a `--timeout` that is not positive (was exit 5), an `--interval` that is not positive (polled with no pause), a negative `--count` (exit 0 with no output) and `--unit-id 0` on client commands (silently read unit 1).
- The docs said `detect` on a device without the SunSpec marker prints `Detected: false` and exits 0; it exits 1 and prints no result, as before.

### Changed

- Go 1.26 or later is required to build from source (was 1.23).
- Built on go-sunspec v0.9.0 (scale factors outside -10..10 are not applied) and go-modbus v1.11.1 (serial, UDP and server fixes).

---

## v0.4.4

**Date:** 2026-11-03
**Previous release:** v0.4.3

### Changed

- Built on go-modbus v1.10.6 (codec count checks compare the full length of a slice) and go-sunspec v0.8.5. No other change.

---

## v0.4.3

**Date:** 2026-11-01
**Previous release:** v0.4.2

### Changed

- Dependency update, no other change. Picks up the go-modbus fix for a response that arrives during `Client.Close`.
- Built on go-modbus v1.10.5, go-sunspec v0.8.3, go-serial v0.2.1.

---

## v0.4.2

**Date:** 2026-11-01
**Previous release:** v0.4.1

### Changed

- Dependency update, no other change.
- Built on go-modbus v1.10.3, go-sunspec v0.8.2, go-serial v0.2.1.

---

## v0.4.1

**Date:** 2026-10-31
**Previous release:** v0.4.0

### Changed

- Policy 1.2: build output in `bin/` and `release/`, a per-package coverage floor, and more tests and CI. No change in behaviour.
- Built on go-modbus v1.10.3, go-sunspec v0.8.1, go-serial v0.2.1.

---

## v0.4.0

**Date:** 2026-10-30
**Previous release:** v0.3.0

### Dependencies

- `go-modbus` v1.7.2 → v1.10.0, `go-sunspec` v0.6.1 → v0.7.1.

---

## v0.3.0

**Date:** 2026-10-30
**Previous release:** v0.2.1

## Summary

Exit codes converge on the organisation table (ADR-0006). **Scripts that test for exit 1 must change.**

| Case | Old | New |
|---|---|---|
| Device is not SunSpec | 1 | 1 |
| Invalid flags or arguments | 1 | 2 |
| Invalid URL, device file, TLS file, point name | 1 | 3 |
| Connection failure, `serve` cannot listen | 1 | 4 |
| Timeout | 1 | 5 |
| Modbus exception, malformed frame, undecodable registers | 1 | 6 |
| Model not on the device | 1 | 8 |
| Permission refused by the operating system | 1 | 9 |
| Output or unexpected error | 1 | 10 |
| Interrupted before a result | killed by the signal | 130 |

### Changed

- SIGINT and SIGTERM now cancel every command through a root context, not only `serve` and `poll`.

### Added

- `SUNSPECCTL_FORMAT` (canonical) and `SUNSPECCTL_OUTPUT_FORMAT`: `json` has the effect of `--json`.

---

## v0.2.1

**Date:** 2026-10-29
**Previous release:** v0.2.0

## Summary

Dependency update for SunSpec devices on Modbus RTU: go-serial v0.1.8 fixes two POSIX serial I/O bugs. No command or flag changes.

### Dependencies

- go-sunspec v0.6.0 → v0.6.1, go-modbus v1.5.0 → v1.7.2, go-serial v0.1.6 → v0.1.8.

### Fixes (from go-serial v0.1.8)

- `Write` no longer loses data when the serial port's output buffer is
  full. It used to return a short count with a nil error (or `n == -1`
  with `EAGAIN`); it now blocks until every byte is written.
- `Read` works when the port's file descriptor is 1024 or higher. It used
  to return a spurious `io.EOF` at once.

### Other

- go-modbus v1.5.0 → v1.7.2 also brings the go-modbus fixes of v1.5.1–v1.7.2; see go-modbus's release notes.
- Documentation: README serve section covers `tcp+tls://`; security contact is security@otfabric.io.

---

## v0.2.0

**Date:** 2026-10-14
**Previous release:** v0.1.0

## Summary

`sunspecctl` moves to go-sunspec v0.6.0 and go-modbus v1.5.0. The device file code now comes from go-sunspec's new `devicefile` package, which also publishes a JSON Schema of the format; the files `capture` and `template` write, the files `serve` accepts and, but for one, the error messages are those of v0.1.0. The reading commands now use a Modbus client that can only send read requests.

## Changes

### Changed

- **Dependencies** — built on go-sunspec v0.6.0 and go-modbus v1.5.0 (v0.1.0: go-sunspec v0.5.1, go-modbus v1.4.2).
- **Device file code from go-sunspec** — parsing, validation, serving, capture, templates and writing of device files are now go-sunspec's [`devicefile`](https://github.com/otfabric/go-sunspec/tree/main/devicefile) package, the same code the OT Fabric SunSpec Explorer uses. Files written and accepted, and the messages for invalid files, do not change, with one exception: a member of the wrong type is reported by Go's JSON decoder, whose message names the Go type, now `File` instead of `deviceFile` (`cannot unmarshal string into Go struct field File.models.0.id of type uint16`). The format has a JSON Schema, `devicefile/devicefile.schema.json` in go-sunspec (`$id` `https://otfabric.io/schemas/sunspec/devicefile-1.schema.json`), referenced from the README.
- **Read-only client** — `detect`, `models`, `read`, `read-model`, `read-point`, `poll`, `poll-model`, `poll-point` and `capture` create their Modbus client with only function codes 0x03 and 0x04 allowed (`sunspec.ReadFunctionCodes()`). No command sent anything else before; now the client refuses any other request before it is sent. `serve` is a server and is not affected.

### Unchanged

- No changes to the commands, flags, text output, JSON output, device files or exit status, other than the type-error message above.

---

## v0.1.0

**Date:** 2026-10-13
**Previous release:** sunspecctl v0.4.2, released from [otfabric/go-sunspec](https://github.com/otfabric/go-sunspec)

## Summary

First release from this repository, and the first that can **serve**: `sunspecctl serve` runs a simulated SunSpec device from a JSON device file, `sunspecctl capture` writes such a file from a real device, and `sunspecctl template` writes a skeleton for the models you choose.

`sunspecctl` used to live in the go-sunspec repository as `cmd/sunspecctl` and was released together with the library, last as v0.4.2. It is now a project of its own with its own releases, and **its version numbering starts again at v0.1.0**. v0.1.0 is the successor of v0.4.2 although its number is lower: the two series are distinguished by repository and module path, not by comparing version numbers. The existing commands, their flags and their output are those of v0.4.2.

## Changes

### Added

- **`serve`** — serves a SunSpec device over Modbus TCP from a device file: models, point values by SunSpec name in engineering units, repeating groups, unit ID and base address, on the address given with `--url`. The file is validated completely before listening; errors name the model and point. `--unit-id` and `--base-address` override the file, `--check` validates and prints the layout without listening, `--json` prints the layout and client writes as JSON. The device shuts down cleanly on SIGINT and SIGTERM with exit status 0.
- **Device file format** — JSON, documented in the README: numbers with scale factors applied for you, enum and bitfield values by symbol name, `null` for not-implemented points, nested `groups`, raw `registers` for vendor models or single points.
- **TLS (`tcp+tls://`)** — new global flags `--tls-cert`, `--tls-key` and `--tls-ca` for Modbus/TCP Security (mutual TLS). `serve` uses them to serve a device over TLS and to accept only clients with a certificate of the given CA; the client commands (`detect`, `models`, `read*`, `poll*`, `capture`) use them to present a client certificate and verify the device. All three are required for a `tcp+tls://` URL, which earlier versions could not use at all, and ignored for other URLs.

- **`capture`** — reads every model of the device at `--url` and writes a device file that `serve` turns back into the same device. Models that decode cleanly are written as point values; models without schema or that do not match their schema are written as raw registers, as are all models with `--raw`. `-o` writes to a file.
- **`template`** — writes a device file with the models given with `--model`, every point present and `null`, one instance of each repeating group.
- **Client writes to a served device** — clients can write the points SunSpec defines as writable; accepted writes are printed. Everything else is refused with Modbus exception 2.

### Changed

- **Repository and module** — the source is `github.com/otfabric/sunspecctl`. Install from source with `go install github.com/otfabric/sunspecctl@latest`; the old path `github.com/otfabric/go-sunspec/cmd/sunspecctl` stays at v0.4.2.
- **Version numbering** — restarts at v0.1.0 in this repository. Tools that only upgrade to a higher version number (package recipes, update scripts comparing `sunspecctl version` output) do not get from 0.4.2 to 0.1.0 by themselves and need to be pointed at this repository once.
- **Downloads** — release archives and checksum files are published on the [releases page of this repository](https://github.com/otfabric/sunspecctl/releases), with the same file name pattern as before (`sunspecctl-<version>-<os>-<arch>.tar.gz` / `.zip`, `sunspecctl-<version>-checksums.txt`). Scripts that download from `otfabric/go-sunspec` need the new URL; see the install section of the README.
- **Dependencies** — built on go-sunspec v0.5.1 (serving was added in v0.5.0) and go-modbus v1.4.2 (v0.4.2 was built on go-modbus v1.3.0; wire format and client behaviour are unchanged).
- **Reads notice a device that changed** — from go-sunspec v0.5.0: when a device no longer has the model that was discovered at an address, `read`, `read-model`, `read-point` and the `poll` commands report `model changed since discovery` for it instead of decoding its registers with the old layout. This matters for long-running `poll` commands, which discover once.
- **Partial read message** — the position in `partial read: read at <address>+<offset>` now counts from the model's ID register rather than from its first data register, because the two header registers are read with the data.

### Unchanged

- No changes to the flags, text output, JSON output or exit status of `detect`, `models`, `read`, `read-model`, `read-point`, `poll`, `poll-model`, `poll-point`, `completion` and `version`, other than the two messages above.

---
