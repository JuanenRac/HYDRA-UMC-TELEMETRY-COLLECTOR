# Changelog

All notable changes to this project are documented here.

## [Unreleased]

## [0.2.8] - Resilient delivery

- A batch the datalake rejects no longer lets the buffer fill up: the delivery goes on with the rest and the samples already confirmed are counted.
- A stop delivers what is buffered, and keeps the rest in the spool (`-shutdown-timeout`).
- A producer that restarts is not taken for one that resends; a late or partial downsample bucket no longer replaces the stored one.
- The spool reaches the disk before it counts, is checked at start, and reports damaged lines.
- `GET /stats` and the log say when deliveries fail and why; `GET /health` answers `degraded` meanwhile.
- Samples the datalake could not store (long names, more than 64 fields, a sequence above 2^53-1) are refused at ingest.
- Tokens from the environment are not printed by `-h`; a loose argument stops the start.
- Routes without a token of their own are answered only under the names of this machine.
- The systemd unit keeps a spool on disk and reads its settings from `/etc/hydra-umc/telemetry-collector.env`.

## [0.2.7] - More deterministic tests and a screenshot

- READMEs: the safety note says which real machines motion commands have moved (a 3D printer and a pick and place machine, not a CNC or a laser).

### Fixed

- The test of the graceful stop of the gRPC server waits until the server is serving before it stops it. It could fail at random with "the listener is still open after GracefulStop", because the stop could arrive before `Serve` had taken the listener.


### Added

- A screenshot in the README, in the eight languages, from a real run with made-up sample data.
- More deterministic tests for the branches the coverage report listed as not fully run: `GET /stats` (wrong method, the metrics token, extra keys that never replace a real counter), the token segment decoder, `Tracker.Save` failures and `AllowThen` (duplicates, stale replays, an accept error that commits nothing), the spool offset file and compaction failures, `gzipBytes` with fixed-seed payloads and the collector `Run` loop (ticker flush and the flush on shutdown).

### Changed

- The README files in the eight languages state the current number of automated tests, 293.
- The lock of the shared tools records the current text of `tools/status_lights.py` and `tools/universal_readme_check.py`.
- The name and e-mail of the author are now in the file headers.

## [0.2.6] - More tests for the coverage gaps, a higher coverage floor and no scheduled workflows

- **The shared project tool is refreshed:** `doctor` counts a CHANGELOG note written right under the version heading, and the ecosystem release check reports a clear problem when `repositories` is not a list.
- **The README is regenerated from its source:** the iOS app is listed as SwiftUI in the related repositories, in the eight languages.

- **The coverage step lists every function that the tests do not fully run, and leaves out the generated protocol buffer files:** the log of the coverage job showed only the last forty lines of the report, which hid the functions with the largest gaps, and the figure counted code that nobody writes by hand.

- **The coverage floor goes from 75 to 83 %:** the figure leaves out the generated files and the tests below reach it.

- **More tests for the gaps of the report:** the CAN ingest route (bad frames, the token, the body cap, a full buffer), the method and token of `/stats`, the loopback check, the dial of the MQTT client (plain, a CA file that is missing or empty, a peer that does not speak TLS), the defaults of the buffer, the duplicate tracker and the anomaly publisher, the buffer size and downsampling switch of the collector, the graceful stop of the gRPC server and the environment switch of `/health`.

- **The shared tool lock no longer names the removed workflow:** `tools/shared_tools.lock.json` drops `dashboard-dispatch.yml`, which is not part of the repository any more.

- **No workflow runs on a timer any more:** the scheduled triggers (and the notice sent to the central dashboard, where there was one) are removed, so GitHub Actions only works on the software of this repository when it changes or when a person starts it.

## [0.2.5] - Hardening and fixes

- **A web page can no longer use this service through the browser of its own machine:** with no token configured, a page opened on the same computer could point its domain at 127.0.0.1 (DNS rebinding) and reach the HTTP API. While the service listens on loopback with no token, a request whose `Host` or `Origin` header does not name this machine now gets `421`; `HYDRA_UMC_TELEMETRY_COLLECTOR_ALLOWED_HOSTS` lists other names to accept (comma separated). A service with a token is not affected.

- **The spool file no longer grows without end, nor replays what it already delivered:** it was only emptied when everything had gone, so a sink that failed now and then under constant traffic left delivered samples on disk for ever, and after a restart all of them were sent again. How far it got is now kept in `<spool>.offset`, and the delivered part is cut off once it is as large as what is still waiting.

- **More tests for the MQTT packet reader, the console sink and the gzip helper, and a floor for the coverage:** the reader of MQTT packets is checked for a stream that ends at each point, a length of more than four bytes and a packet above the limit, the PUBLISH reader for every short or impossible form, the console sink for a writer that fails and a sample that cannot be written as JSON, and the partial-write error and the gzip helper round trip. The coverage job now fails under 75 % of statements, below the 76.5 % measured on main.

## [0.2.4] - Safer tokens in transit and source identity binding

- **With mutual TLS a client can be tied to its own source id:** `-grpc-bind-source-to-cn` (off by default) accepts a sample only when `source_id` is the common name of the verified client certificate or starts with it and a colon; anything else is `PERMISSION_DENIED` and counted in `grpc.rejected_source`. Tests with certificates made in the test.
- **Damaged files and other encodings:** the identity key, gRPC token and MQTT password files and the `CanIds` contract may carry the byte order mark of an editor of Windows (UTF-16 secrets are refused); a contract file with content after the document is refused instead of loading the part that is whole; a disk spool removed or cut while the collector runs no longer stops delivery for good; a torn last line is cut in place, and the deduplication window reaches the disk before it replaces the previous file. Tests added.
- **The datalake token is no longer sent in the clear to another machine without saying so:** `-datalake-url` with a token over plain http to a host that is not this machine stops the start, as the broker and the anomaly detector already did; `-datalake-allow-plaintext` allows it on a network you trust. Test added.
- **`-grpc-allow-anonymous` no longer allows the bearer token in clear text:** the same switch meant "no credential" and "token without TLS", so someone who opened a listener for a test and later added a token sent it in the clear without a warning. The token without TLS beyond loopback has its own switch, `-grpc-allow-plaintext-token`. A start that relied on `-grpc-allow-anonymous` for that now stops with the new message. Tests added.
- **Simulation bench part two:** `collector/collector_simulation_faults_test.go` (4 more scenarios, fixed seed) draws the faults that the first part does not: a collector that crashes with samples on its disk spool and starts again with its saved state, a producer that the lake rejects for good while the lake flaps for the others, a spool that fills up, and the real sink against an HTTP twin of the lake that answers 503 and 500, resets the connection and loses the answer of a sample it stored. The order of each producer is kept and nothing accepted is lost; the only duplicates are those of a lost answer. `docs/SIMULATION.md` lists the scenarios and the physical tests that are still pending, and the evidence of the manifest is now `simulator`.


## [0.2.3]

- **The SDK pin and the shared tools are up to date:** the SDK dependency names the newest release tag, and the shared tools are the canonical copies again.
- **Comments describe what the code does, not what it used to do:** the comments of the buffer, the collector, the duplicate tracker, the datalake sink, their tests and the version bump script say the present behaviour and the reason for it. Comments only: no behaviour changes.
- **Comments describe what the code does, not what it used to do:** the comments of the buffer, the collector, the duplicate tracker, the datalake sink, and their tests say the present behaviour and the reason for it. Comments only: no behaviour changes.
- **After an outage, samples that wait on the disk spool are no longer overtaken by newer ones:** while any part of the spool was still pending, the newer samples of the buffer were written to the data lake straight away, so a producer's samples could arrive out of order. The newer batch now queues behind the spooled ones until the spool is empty.

- **gRPC is raised to 1.83.2 (with the network, system and text libraries it pulls in):** the release fixes a crash of servers that use the xDS feature when a request lacks the authority header; the floor that the dependency test enforces moves up with it, so the old version cannot come back.

- **The deduplication window can be kept across a restart (off by default):** `-dedup-state <file>` writes the window of every producer (atomically, every `-dedup-state-interval`, 30 s by default, and at shutdown) and reads it at start, so a producer that resends its last unacknowledged messages right after the collector came back is not counted twice. A file written for another window or version, or one that cannot be read, is refused and the window starts empty; without the flag nothing changes. 7 tests in `dedup` and `collector`.
- **Two CAN frames of one signal in the same millisecond no longer collide downstream (`-can-sequence`, on by default):** a CAN frame is stamped with its arrival in milliseconds, so a burst gave several readings the same identity (source, kind, field, timestamp) in the datalake, which kept only the last. Every decoded frame now carries a growing `sequence`, and the datalake already keeps the sequence in the identity of a point (its own migration), so the readings stay apart; `-can-sequence=false` sends none, as before. Tests with simulated frames only.

- **Dependencies with security fixes updated:** `google.golang.org/grpc` 1.74.2 to 1.83.1 and `golang.org/x/net` 0.40.0 to 0.55.0 (with `protobuf`, `x/sys`, `x/text` and the gRPC `genproto` module that come with them); the module needs Go 1.25, so the Dockerfile builds with `golang:1.25-alpine`. `src/deps_floor_test.go` (2 tests) keeps these modules at or above the fixed releases and the build image at least as new as `go.mod`.

- Build version synchronized with `hydra-umc.project.json` and the repository-native version source.

## [0.2.2] - A gRPC ingest, CAN frames read with the identifiers of the CAN contract and a Dockerfile of its own

- **The bit rate of the tool head bus comes from the CAN contract (`Table.ToolHeadBitRate`):** the `tool_head` section now gives 1 Mbit/s (the heads move to it, like STACK A) and an optional `legacy_bit_rate_bps` (500 kbit/s) for heads not updated yet; both are checked when the file is read (10 kbit/s to 1 Mbit/s) and the reader never chooses a rate by itself. 1 new test.

- **A frame of the emergency stop becomes a sample when the contract describes it:** with the `estop_frame` section of the CanIds contract (the 8 bytes, the kinds TRIP, RELEASE and ALIVE, the sources: the brain, the slot boards 1 to 8, the bridge), a frame on the stop identifier is a `estop_frame` sample of the source `stack` with the kind, the detail (the reason of a TRIP or the state of an ALIVE), the source, the epoch, the sequence and `malformed`. A frame that is not well formed (length, a complement that does not match, an unknown kind or source) is reported with `malformed` 1 and counted in `badPayloads`, never dropped, because the node that receives it treats it as a stop. The section is checked when the file is read, as is the optional `tool_head` section (the identifiers and names of the URTC tool head bus, `Table.ToolHeadName`). Without the section the stop is counted and left alone, as before. 6 new tests.

- **A gRPC ingest, off by default (`-grpc-addr`):** the service `TelemetryIngest` of the SDK (`contracts/proto/hydra_telemetry.proto`, generated copy in `src/grpcin/pb`) with `Push` (one sample) and `PushStream` (many; a bad one is counted in the answer and the stream goes on). A sample takes the same road as every other input (`IngestSample`), so nothing is accepted that the HTTP route would refuse: a bad sample is `INVALID_ARGUMENT`, a full buffer is `UNAVAILABLE` (the client retries), a resent `(source, sequence)` is acknowledged as done, a message over 64 KiB is `RESOURCE_EXHAUSTED` and a stream is closed after 100000 samples. Who may call: a bearer token read from a file (`-grpc-token-file`, 16 characters at least, compared in constant time), TLS (`-grpc-tls-cert`, `-grpc-tls-key`) and, with `-grpc-client-ca`, mutual TLS. A listener beyond loopback needs a token or a client certificate (or `-grpc-allow-anonymous`), and a token in clear text beyond loopback is refused. `GET /stats` shows `grpc` (accepted, rejected, unauthorized). **First third-party dependency:** `google.golang.org/grpc` and `google.golang.org/protobuf` (and what they bring); everything else is still the Go standard library. 16 tests with a real server and client in the process, certificates made by the test, and the collector behind it.

- **CAN frames can be read with the identifiers of the CanIds contract (`-can-ids FILE`, off by default):** the file is `contracts/can_ids.json` of the SDK, the document the firmware tables are written against. With it `POST /ingest/can` classifies a frame by its identifier (`slot_base + slot * slot_window + offset`): the health frame of a controller board becomes a `board_health` sample of the source `board-<slot>` (sequence, tx and rx errors, stalls, uptime and one 0/1 field per flag), the other known frames and the emergency stop are counted and accepted without a sample, and an identifier the contract does not list or a health frame with a wrong marker, length or check byte is an ingest error. The file is checked when it is read (11-bit identifiers, offsets inside the window and used once, the stop outside the slots), so a wrong one stops the start. Without the flag the v0 convention is untouched. `GET /stats` shows `can`. 13 tests.

- **A Dockerfile of its own:** a two-stage image (the static binary built from `src/`, then a small runtime image) that runs as a user without root, listens on every interface on the port of the systemd unit (8092), declares a `/data` volume for the spool, keeps the token out of the image (it is passed in `HYDRA_UMC_TELEMETRY_COLLECTOR_TOKEN`, and the program still refuses a non-loopback address without one) and checks health by opening the port, because `GET /health` is closed unless the operator opens it. `src/dockerfile_test.go` (5 tests) checks that it copies files that exist, builds and starts the same binary, uses the port of the unit and holds no secret; the image itself is built only where Docker is available.

## [0.2.1] - The build test of the repository compiles only on CI or when allowed: for the stacks that compile (rust, go, android, flutter, firmware-c), tools/buildtest.py prints BUILDTEST=SKIPPED with exit status 2 on a plain PC, never a... (and 3 more changes)

- **The build test of the repository compiles only on CI or when allowed:** for the stacks that compile (`rust`, `go`, `android`, `flutter`, `firmware-c`), `tools/build_test.py` prints `BUILD_TEST=SKIPPED` with exit status 2 on a plain PC, never a pass; `ALLOW_LOCAL_BUILD=1` allows it and a CI runner always may. The `python` and `node` stacks are not locked.

- **The identity of HYDRA-UMC-SERVER, off by default (`-identity-key-file FILE`, or `HYDRA_UMC_TELEMETRY_COLLECTOR_IDENTITY_KEY_FILE`):** the service verifies the signed token (HS256 JWT with `exp`, `username` and `role`) that the server issues at login and accepts it next to its own token. A viewer may read but not change, and a request with no credential is refused even on loopback, `GET /health` and `GET /stats` included: nothing is open. An address that is not loopback no longer needs a token of the service. The key is the signing key of the server, read from a file that only the group of the service may read, at least 32 characters; without the switch nothing changes.

- **A uniform `GET /health`, closed by default, and the manifest declares it:** `-health-open` (or `HYDRA_UMC_TELEMETRY_COLLECTOR_HEALTH_OPEN=1`) makes the collector answer `GET /health` with `{"status": "ok", "service": ..., "version": ...}`, the same body in every service of the family; without the switch the route answers `404` like a route that does not exist. A caller that is not on loopback must present the ingest token or the metrics token (`401` otherwise), the body carries no path, configuration or secret, and `service.health_path` of the manifest is `/health` now (the health checks ask `/stats` after a `404`). 4 tests.

- **Compressed batches towards the datalake (off by default, `-datalake-gzip`):** each `POST /ingest/batch` goes with `Content-Encoding: gzip`, which saves bandwidth on a slow link. The datalake reads compressed bodies only when it runs with `--accept-gzip`; against one that does not, the first compressed batch is answered `400`, the collector repeats it plain, remembers it and keeps sending plain bodies, so no batch is lost. 2 tests.

## [0.2.0] - The collector can stream windows of a field to the anomaly detector, with optional overlapping windows, both off by default

- **Overlapping windows to the anomaly detector (off by default):** `kind/field=window@percent` (for example `vibration/accel=1024@50`) or `-anomaly-overlap` makes each window start with that share of the newest values of the one before, from 0 to 90 percent, so the detector scores a sliding signal instead of separate blocks. The default is 0, which sends exactly the windows of before; the confirmed samples are still kept once, the series never holds more than one window and the bounded queue still drops the new window when it is full.
- **Stream to the anomaly detector (off by default):** `-anomaly-url` with `-anomaly-rules kind/field=window` (for example `vibration/accel=1024`) collects the values of that field per source and sends every full window to `POST /detectors/{sourceId}/{kind}/{field}/detect` of HYDRA-UMC-ANOMALY-DETECTOR as soon as the datalake has confirmed the samples (after a partial delivery only the confirmed ones), besides the batch path. It is best effort and never holds up the delivery: a bounded queue (`-anomaly-queue`) drops the new window when full, at most `-anomaly-max-series` signals are tracked, and an unreachable detector or a series without a baseline only raises a counter. The token comes from `-anomaly-token` or the environment and is not sent in the clear to another machine unless `-anomaly-allow-plaintext` is given. `GET /stats` reports `anomaly` (windows, sent, anomalous, notFitted, errors, dropped, last score).

## [0.1.9] - Downsampling per kind, the vulnerability check of the Go libraries and staticcheck in the CI

- **Downsampling per kind (`-downsample kind=intervalMs[:function]`):** the samples of a high-frequency kind are folded into one sample per time bucket and source (mean, min, max, last or sum of every field) before they are buffered, so a vibration or current read at 1 kHz does not fill the history with rows nobody looks at. It is off by default; a closed bucket is never lost when the buffer is full, the open buckets are delivered on shutdown, and `/stats` and `/metrics` count the folded samples, the buckets and the backlog.
- **README in the universal layout:** the README and its seven translations follow the layout that the four families share (22 sections in a fixed order), with an architecture picture and a repository-structure picture drawn from `docs/architecture.json` and `docs/structure.json`; the CI validator checks both pictures and the file tree.

- **The CI looks for known vulnerabilities of the Go libraries (it only warns):** `govulncheck` runs after `staticcheck` and writes a warning in the log when it finds some, without failing the check, because the standard library of the runner can have vulnerabilities that this code does not call.
- **The layout of the README is checked in the CI:** the validator runs `tools/universal_readme_check.py` and lists, as a warning, what differs from the universal layout of the README.
- CI runs `staticcheck` and fails when `go mod tidy` would change `go.mod` or `go.sum` (both are clean today).

## [0.1.8] - The state of the bridges can be read from MQTT and the buffer is a real ring

- **The state of the bridges can be read from MQTT** (`src/mqttin`, standard library only): with `-mqtt-url` the collector subscribes to `hydra/bridges/+/state` and `.../availability` and buffers `bridge_state` samples (every number and flag of the state, a `machine_state.<value>` flag, stamped with `observed_at`) and `bridge_availability` samples; a retained state older than `-mqtt-max-age` is skipped, a full buffer refuses like any other input, the connection comes back with a growing pause, and `GET /stats` reports `mqtt`. TLS with an optional authority file; the password comes from `-mqtt-password-file` or the environment, never from the command line, and credentials over a plain connection to another machine need `-mqtt-allow-plaintext`. Off by default. Tried against a minimal broker written for the tests, not against the ecosystem's broker.
- **The buffer is a real ring**: samples live in one circular queue per priority level, stamped with their arrival, so a push into a full buffer that drops the least important sample costs a few steps however many are queued (it used to scan all of them and shift the slice under the lock), and a drain no longer keeps the old array alive. A test checks it against the previous implementation over random sequences of push, drain, reserved drain, settle and requeue (identical answers, order, counters and oldest timestamp), and another that a full buffer does not scan what is queued.
- Each flush goes to the datalake in one batch request (`POST /ingest/batch`, up to 1000 samples, one transaction) instead of one request per sample; a datalake without that route is detected and the old per-sample delivery is used, and a rejected batch is repeated sample by sample so only the invalid sample is discarded. `-datalake-batch=false` turns it off.
- `-spool <file>` keeps the samples of a long datalake outage on disk (bounded by `-spool-max-bytes`), keeps accepting new ones meanwhile and replays them first when the datalake is back; it is off by default.
- `-priority kind=level,...` lets a full buffer drop the least important queued sample for a more important one, counted in `evicted`; it is off by default.
- `-datalake-permanent-statuses` lists HTTP client errors (for example 401, 403, 404) that discard the sample instead of retrying for ever; the default keeps retrying.
- `-metrics-token` makes `GET /stats` and `GET /metrics` require a bearer token; the default leaves them open.
- `GET /stats` and `GET /metrics` report the latency of the last and the slowest flush, the age of the oldest buffered sample, the evicted samples and the spool.
- Building no longer changes the version; raising it is the explicit `bump` command (`python tools/hydra_project_tool.py bump`). The build scripts only report the version they built, and CI fails if a build script runs a bump.
- The banner follows the animated style of the ecosystem banners, with the name, the kind and the technologies of the project.
- Added `tools/hydra_project_tool.py`: the same `validate`, `test`, `version`, `status` and `bump` commands in every repository. The checks run with `HYDRA_UMC_CI=1` and fail if the version changes; only `bump` changes it.

## [0.1.7]

- Maturity is functional: nothing here has been verified on real hardware yet.
- The READMEs say, in the eight languages, what is planned and what has only been tested against fakes, emulators or fixtures, and carry a short safety and security status note.

## [0.1.6] - A producer restart no longer loses its samples, an outage no longer discards the oldest ones

- **A restarted producer is recognised.** A device that restarts begins its sequence counter again, and every sample below the highest sequence it had sent (minus the window) was rejected as a duplicate with a `200`, so a producer that had reached 1,000,000 lost the next million samples without any error. A sequence that falls behind the window and is no larger than the window (the counter started over), or the third of a run of increasing numbers behind it, is now accepted as a restart: the producer's state is reset and `producerResets` in `/stats` (and `/metrics`) counts it.
- **A sink outage no longer discards the oldest samples.** The batch being delivered gave its slots back to the buffer, ingestion filled them during the outage, and the requeue of the failed batch then discarded it (the oldest data) at 500 samples every 2 seconds. The batch now keeps its slots until it is settled, so the buffer fills up and ingestion answers `503` instead; nothing that was accepted is lost, and it is delivered in order when the sink is back. `/stats` gains `inFlight`.
- A sample the sink rejects as invalid no longer causes the samples written just before it to be sent again (only what comes after it is retried), and a `413` is treated as permanent like a `400`; a `401`, `403` or `404` (a wrong token or URL) keeps the samples waiting instead of discarding them.
- The duplicate check no longer grows without limit: a made-up `sourceId` per request used to add a tracked producer for ever (and a rejected sample created one); at most 10000 are remembered and the one silent the longest is forgotten. `sourceId` has at most 128 visible ASCII characters.
- A timestamp in seconds instead of milliseconds, or more than 5 minutes ahead of the clock (`-max-future-skew`), is refused with `400`.
- `-buffer`, `-batch-size` and `-flush-interval` that are zero or negative stop the start (a negative batch size crashed the flush loop; zero never drained the buffer; a non-positive interval panicked the ticker).
- `-datalake-token` (or `HYDRA_UMC_DATALAKE_TOKEN`) is sent as a bearer token with every sample, for a HYDRA-UMC-DATALAKE that requires one to write.
- Documentation: the README no longer promises "thousands of messages per millisecond" or "zero data loss" without saying what holds (about 250 samples per second with the defaults; the buffer is in memory), says that nothing in the ecosystem sends data to the collector yet, and describes the sink's partial-failure behaviour as it is; `docs/API.md` documents the restart handling, the new checks and the new counters.

## [0.1.5] - Bounded bodies, optional token, fail-closed network binding

- **Bounded request bodies:** `POST /ingest/can` and `POST /ingest/ws` read the whole body with no limit (`io.ReadAll`, an unbounded JSON decoder), so one oversized request could exhaust memory. Both are now capped at 1 MiB and answer `413` beyond it; a malformed body is still a `400`.
- **Optional bearer token:** `-token` (or `HYDRA_UMC_TELEMETRY_COLLECTOR_TOKEN`, at least 16 characters) makes the two ingest routes require `Authorization: Bearer <token>` (compared in constant time, `401` otherwise); `/stats` and `/metrics` stay open for a local scraper.
- **Fail-closed network binding:** a non-loopback `-addr` (including a bare `:8092`) with no token is refused at startup unless `-allow-anonymous` is passed; the loopback default is unchanged.
- **Server timeouts:** the HTTP server now sets read-header, read, write and idle timeouts and a header size cap, so a slow or stalled client can no longer hold a connection open indefinitely.
- **Tests:** new tests cover the token (missing, wrong, wrong scheme, correct), the 413 cap on both routes, open `/stats` and `/metrics`, and the startup guard (loopback detection and the refuse/allow matrix); the binary was also checked end to end. `docs/API.md` documents the new `401`/`413` responses.
- **Docs:** a README in Portuguese (`README_por.md`) joins the other translations.

## [0.1.4] - A full buffer can drop the least important sample first

- `buffer.Ring.SetPriority` installs an optional drop policy: when the ring is full, a more
  important sample evicts the least important queued one (oldest among equals); a sample no
  more important than anything queued is still rejected with `ErrFull`. `PriorityByKind`
  builds the policy from a kind table and `Evicted()` counts what was dropped. Without a
  policy nothing changes: a full ring rejects the newcomer. Three new tests.

## [0.1.3] - Partial-batch requeue, Prometheus metrics, finite field validation

- **Partial-batch requeue on a transport failure:** a failed `DatalakeSink`
  write used to requeue the WHOLE batch, including whatever prefix had
  already gotten a real `202` from DATALAKE before the failure - that
  prefix got resent on the very next retry and landed as a duplicate row.
  `DatalakeSink.Write()` now returns a `*PartialWriteError` reporting
  exactly how far its own per-sample loop got; `FlushOnce` requeues only
  the real, never-attempted remainder. A `Sink` that can't offer that
  signal still falls back to the same safe whole-batch requeue as before.
- **`GET /metrics`:** exposes the same live ingestion/drop-rate counters
  `GET /stats` already tracks, in real Prometheus text exposition format -
  no new dependency, stdlib `fmt.Fprintf` only.
- **Finite telemetry field validation:** rejects empty field names and
  `NaN`/infinite numeric values before they reach the buffer or an
  external sink. CAN decoding now performs the same validation as JSON
  ingestion, so malformed sensor payloads fail at the protocol boundary
  instead of becoming a delayed downstream error.
- **`main.go`**'s `-addr` flag now defaults to `127.0.0.1:8092` instead of
  `:8092` - an unqualified port binds every interface, and this HTTP API
  (`POST /ingest/can`, `POST /ingest/ws`, `GET /stats`) has no
  authentication of its own. The real CM5 deployment was never exposed
  (`systemd/hydra-umc-telemetry-collector.service` already pins
  `127.0.0.1:8092` explicitly), but running the binary directly without
  `-addr` - local dev, a manual invocation - listened on every interface
  by default. README run examples updated to match in every language.

---

## [0.1.2] - Real sustained-reconnection coverage (50 cycles) for dedup's own reorder window

- New `TestCollector_FiftySustainedReconnectCyclesNeverLeakOrMisbehave`:
  50 simulated disconnect/reconnect cycles against the same device (300
  total new sequences, comfortably past `dedup`'s own 256-sequence
  reorder window) - every other reconnect test in this repo only ever
  exercised a single disconnect/reconnect. Proves the window's own
  prune-as-you-go bookkeeping (`commitLocked`'s `floor` deletion) stays
  correct across many successive prunes, and that the tracker is still
  genuinely alive and functional after sustained churn. Confirmed to
  fail (a real duplicate wrongly accepted) against a deliberately
  widened `floor` calculation, restored before committing.
- 51/51 `go test ./...` pass; `go vet ./...` and `go build ./...` clean.

## [0.1.1] - A rejected-for-full-buffer sample can now actually be retried

- `ingest()` used to call `dedup.Allow` and, separately, `buf.Push` right
  after - `Allow` committed the sequence as permanently seen the instant
  it returned true, entirely independent of whether the following
  `buf.Push` then actually succeeded. A full buffer meant the sample was
  dropped, but dedup's own state still said "already buffered" - a
  legitimate retry of the exact same sample (a producer backing off after
  the 503 a full buffer causes and resending) was rejected as a duplicate
  forever, permanent silent data loss for a producer doing everything
  right.
- Add `dedup.Tracker.AllowThen`: holds the tracker's own lock across the
  whole check-then-buffer-then-commit decision, only marking a sequence
  as seen once the caller's own accept (the real buffer push) succeeds.
  Also closes a concurrency gap: two producers racing the identical
  (sourceId, sequence) can no longer both be told "yes, new" while the
  buffer disagrees about what actually got persisted.
- Add real regression coverage confirmed to fail without the fix and
  pass with it: the exact fill/reject/free-capacity/retry sequence the
  finding's own acceptance criteria describes, plus the same scenario
  repeated with concurrent producers racing for the same sample.

## [0.1.0] - A permanently-rejected sample no longer blocks the queue forever

A real gap (P1):

- **The bug.** `Collector.FlushOnce` requeued the WHOLE drained batch on
  ANY sink failure, including a sample DATALAKE permanently rejected as
  invalid (a real HTTP 400 via `sink.InvalidDataError`). Requeuing put
  that same poisoned sample right back at the front of the buffer, where
  the very next flush attempted it again, failed the identical way, and
  requeued it again - forever. Every real, valid sample behind it in the
  queue was blocked indefinitely by one sample that was never going to
  succeed no matter how many times it was retried.
- **The fix.** `sink.InvalidDataError` now carries the exact `Index` of
  the rejected sample within the batch `DatalakeSink.Write` was given
  (it already sends one HTTP request per sample and stops at the first
  failure, so it always knows exactly which one failed). `FlushOnce` uses
  this to quarantine - permanently drop, never requeue - exactly that one
  sample, while the rest of the batch is still requeued and retried
  normally. A transport-level failure (or a sink that can't identify the
  offending sample) still requeues the whole batch, unchanged.
- **Real reporting, not a silent discard.** A new `Stats().Quarantined`
  counter (exposed as `quarantined` in `GET /stats`) counts every sample
  discarded this way - distinct from `invalidDataErrors` (flush attempts,
  not samples) and from `dropped` (a full-buffer capacity limit, not a
  permanent rejection).
- 4 new tests: the exact `[valid, POISONED, valid]` reproduction (only
  the poisoned sample is dropped, the survivors flush successfully on
  the very next attempt), the single-sample-batch edge case, a direct
  `quarantineSample` unit test (including the out-of-range-index
  fallback), and a `DatalakeSink` test confirming `Index` names the real
  batch position, not just the HTTP call number.

## [0.0.9] - Real CM5 deployment

- **`systemd/hydra-umc-telemetry-collector.service`** (new) - loopback-only
  unit for `HYDRA-UMC-OS/provisioning/install_telemetry_collector.sh`
  (new, that repo), which builds this pure-Go binary on-device (`go.mod`
  lives in `src/`, the one build-shape difference from the sibling Go
  services). Wired to HYDRA-UMC-DATALAKE's real `POST /ingest`, already
  installed loopback-only on the same CM5, via `-datalake-url`. Real gap
  found while testing against actual CM5 hardware: the real
  ingestion pipeline had never been built or installed anywhere.

## [0.0.8] - Real ecosystem live-status opt-in

- **`hydra-umc.project.json`** declares its real `service.port` (8092)
  and `health_path` (`/stats`) - HYDRA-UMC-SERVER's ecosystem status
  endpoint now does a real HTTP GET against it (expecting 2xx) instead
  of only reporting static manifest metadata.

## [0.0.7] - Fixed after live end-to-end testing

- **`sink/sink.go`** doc comment - said DATALAKE "has no ingest endpoint
  of its own yet" and that there was "nothing real to write an HTTP/gRPC
  sink against today". That went stale when `sink/datalake.go`'s
  `DatalakeSink` (a real client against DATALAKE's `POST /ingest`) was
  added - `main.go`'s own comment already described it correctly. Reworded
  to describe what actually exists today: `ConsoleSink` as the honest
  default for local development/no-DATALAKE deployments, `DatalakeSink`
  as the real, already-wired alternative.

## [0.0.6] - Real sequence deduplication and transport-vs-invalid-data error classification

- **`Sample.Sequence`** (new, optional `uint64`) - a per-producer monotonic counter a real device can attach; `0`/omitted means "not provided" and behaves exactly as before, unchanged.
- **`src/dedup` (new package)** - `Tracker.Allow(sourceID, sequence)`, a real, bounded (256-entry-per-source) reorder-window deduplicator: the exact `(sourceId, sequence)` pair rejected if already seen or stale (far behind the source's own high-water mark), a genuinely reordered-but-recent sequence still allowed. This is the real mechanism behind "a device that reconnects and resends its last few unacked messages doesn't inflate ingest counts" - `collector.go`'s `ingest()` now checks it before buffering, returning the new `ErrDuplicate`. `POST /ingest/{can,ws}` treats a duplicate as an idempotent `200 {"status": "duplicate"}`, not an error - a real reconnect shouldn't look like a client failure.
- **`sink.InvalidDataError`** (new) - `DatalakeSink` now distinguishes a real HTTP 400 from DATALAKE (the data itself was rejected - retrying the identical bytes won't help) from any other failure (network error, timeout, 5xx - a real transport problem, where a retry might succeed). `collector.go`'s existing all-or-nothing requeue-and-retry behavior is unchanged either way - this only makes the *reason* a flush failed visible, via two new `Stats`/`GET /stats` fields: `invalidDataErrors` and `transportErrors`.
- New `GET /stats` fields: `duplicates`, `invalidDataErrors`, `transportErrors` - all additive, existing fields unchanged.
- 16 new tests across `dedup` (new package, 7 tests), `collector` (5 new: duplicate rejection, a real disconnect/reconnect-resend scenario, samples without a sequence are never deduplicated, invalid-data vs. transport classification), `sink` (3 new: a real 400 classified as invalid data, a real 500 and a real connection failure both classified as transport), and `api` (1 new: the real end-to-end reconnect-resend round trip through `POST /ingest/ws` and `GET /stats`) = 43 total, all passing (`go test ./...`, `go vet ./...` clean).
- Real verification beyond the test suite: ran the actual compiled binary with a 3-sample buffer, sent sequences 1 and 2 over real HTTP, resent sequence 2 (simulating a reconnect) and confirmed a `200 duplicate` with `ingested` still at the pre-resend count, then filled the buffer and confirmed a real `503` backpressure response - `GET /stats` afterward showed `ingested=3, duplicates=1` exactly.

## [0.0.5] - Real HYDRA-UMC-DATALAKE sink

- **`src/sink/datalake.go`** - `DatalakeSink`, a real `Sink` implementation
  that writes each sample to a running HYDRA-UMC-DATALAKE instance's
  `POST /ingest` (one HTTP request per sample - DATALAKE's own API is
  single-sample, not batch). Selected via the new `-datalake-url` flag;
  `ConsoleSink` remains the default for running this collector standalone.
- Honest, documented limitation: a batch that fails partway through
  causes the whole batch to be requeued by `collector.go`'s existing
  retry logic, so already-written samples get re-sent and land as
  duplicate rows in DATALAKE on the next successful flush - at-least-once
  with occasional duplicates, not silently dropping data. Real
  exactly-once delivery (idempotency keys, upserts on the DATALAKE side)
  is future work, not attempted here.
- Verified for real: 3 new `sink` package tests against a real
  `net/http/httptest.Server` implementing DATALAKE's actual `POST
  /ingest` contract (202 on success) - one confirms every sample in a
  batch is delivered with its content intact, one confirms a non-202
  response is treated as a real failure, one confirms a batch stops
  sending at the first failure rather than continuing past it.

## [0.0.4] - Real ingestion pipeline: CAN/WS parsing, bounded buffer, retry-on-outage delivery

- **`src/telemetry`** - `Sample`, the normalized shape both heterogeneous
  sources parse into. `ParseCANFrame`/`EncodeCANFrame` implement a real,
  round-tripping 8-byte CAN payload format (this project's own v0
  convention - the ecosystem's real CAN ID tables live in HYDRA-UMC's and
  URTC's own firmware docs, not guessed at here). `ParseWSMessage` parses
  and validates the JSON telemetry format.
- **`src/buffer`** - `Ring`, a real bounded, concurrency-safe FIFO.
  `Push` rejects (`ErrFull`) instead of silently overwriting when full -
  "zero data loss" and "drop the oldest reading when busy" are
  contradictory promises, so this buffer keeps the honest one. `Requeue`
  puts samples back at the front after a failed delivery.
- **`src/sink`** - the `Sink` interface + `ConsoleSink`, a real (not a
  no-op stub) destination standing in for HYDRA-UMC-DATALAKE, which has
  no ingest endpoint of its own yet.
- **`src/collector`** - the real orchestration: `IngestCAN`/`IngestWS`
  parse and buffer; `FlushOnce` drains a batch and writes it to the sink,
  requeuing the WHOLE batch at the front on failure instead of losing it
  - the actual mechanism behind "Buffered Delivery: zero data loss during
    temporary database outages", not just a comment saying so.
- **`src/api`** - plain JSON/HTTP surface (stdlib `net/http`): `POST
  /ingest/can`, `POST /ingest/ws`, `GET /stats`. A full buffer reports
  HTTP 503, not a silent drop.
- **`src/main.go`** - now wires everything together and starts a real
  HTTP server + background flush loop, instead of only printing identity
  and exiting. `build.sh`/`build.bat`'s old "run it once to verify" step
  was removed - the entry point is now a real long-running server, so
  running it from inside the build script would hang the build instead
  of verifying anything.
- Verified for real: `go build ./...`, `go vet ./...` clean; 24 `go test
  ./...` cases across all 5 packages, including a CAN frame round-trip
  test, a concurrent-push safety test for the buffer, and - the one that
  matters most for this project's own core promise - a test that fails a
  sink write, confirms the batch is requeued (not lost), then confirms
  the SAME samples (order preserved) are delivered once the sink
  recovers. Additionally smoke-tested the compiled binary end-to-end:
  real `curl` requests ingesting one WS sample and one CAN frame,
  confirmed both normalized and flushed correctly via `/stats` and the
  sink's own stdout output.
- `build.sh`/`build.bat`/`run.sh`/`run.bat` updated with the
  ecosystem-wide no-auto-close convention (`pause` in `.bat`, an `EXIT`
  trap in `.sh`) and argument forwarding, matching every other project
  across the ecosystem.
- What's still not real, on purpose: a real
  HYDRA-UMC-DATALAKE sink (DATALAKE has no ingest endpoint yet), a real
  CAN bus / WebSocket stream from HYDRA-UMC-SERVER (this collector is
  fed via its own HTTP endpoints today, not a live listener), and
  integrating the CAN wire format against the ecosystem's actual
  documented CAN IDs.

## [0.0.2] - Initial scaffolding

- **`src/main.go`** - minimal real entry point. No collection logic yet - aggregating per-robot telemetry ahead of HYDRA-UMC-DATALAKE's own ingestion lands in a later pass.
- **`src/version.go`** - version identity (`Version` constant). Module root is `src/`, not the repo root.
- **`build.sh` / `build.bat`**, **`run.sh` / `run.bat`** - `go build ./...` from inside `src/` and run the resulting binary.

## Earlier history

### Documentation - Real HTTP API reference

- **`docs/API.md`** (new) - every real endpoint (`POST /ingest/can`,
  `POST /ingest/ws`, `GET /stats`) documented from the actual handler
  code in `api.go`, the exact 8-byte CAN frame encoding in `telemetry/can.go`
  (signal type byte + little-endian float32), and every `Stats` field's
  meaning in `collector.go` - including the exact `buffer: full` error
  text for the real `503` backpressure case. Documentation-only - no
  code changed, no version bump.

---
