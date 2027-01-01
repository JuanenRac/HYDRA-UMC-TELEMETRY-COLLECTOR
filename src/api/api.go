// HYDRA-UMC-TELEMETRY-COLLECTOR - api/api.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0 - see LICENSE
//
// Plain JSON/HTTP surface (stdlib net/http, no framework) over
// collector.Collector - same convention already established by
// HYDRA-UMC-JOB-DISPATCHER for this kind of ops-facing control/ingest
// surface. A real CAN bus and a real WebSocket stream from
// HYDRA-UMC-SERVER aren't available yet - POST /ingest/can and /ingest/ws let a real
// caller (or a test/curl) feed this collector genuine frames without
// needing that hardware/network dependency to prove the pipeline works.
package api

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/JuanenRac/HYDRA-UMC-TELEMETRY-COLLECTOR/buffer"
	"github.com/JuanenRac/HYDRA-UMC-TELEMETRY-COLLECTOR/collector"
)

// DefaultMaxBodyBytes caps one ingest request body. A sample is a few
// hundred bytes; the cap is generous but bounded so a client cannot make
// the collector buffer an arbitrarily large body.
const DefaultMaxBodyBytes = 1 << 20

// Options configures the optional protections of the HTTP surface. The zero
// value is the original open behaviour (loopback-only deployments).
type Options struct {
	// Token, when set, must be presented as "Authorization: Bearer <token>" on
	// the two ingest routes (the write path). /stats and /metrics stay open so
	// a local scraper needs no secret.
	Token string
	// MaxBodyBytes caps one ingest body; zero means DefaultMaxBodyBytes.
	MaxBodyBytes int64
	// MetricsToken, when set, must be presented as "Authorization: Bearer <token>" on
	// /stats and /metrics too (it may differ from Token, so a scraper needs no write
	// access). Empty keeps the two routes open.
	MetricsToken string
	// HealthOpen opens GET /health. Closed (the default), the route answers 404 like a route that does not exist. Open, it answers 200 to a
	// caller on loopback; any other caller must present the ingest token or the metrics token (401 otherwise), and a collector with
	// no token never answers a caller that is not on loopback.
	HealthOpen bool
	// IdentityKey, when set, is the signing key of HYDRA-UMC-SERVER: a valid signed token of the server is then accepted next to the tokens above (a viewer may read
	// but not ingest), and nothing is open any more, not even /stats, /metrics or GET /health, and not from this machine. Nil leaves the earlier rules.
	IdentityKey []byte
	// Service and Version name the collector in the body of GET /health.
	Service string
	Version string
	// ExtraStats, when set, adds its keys to the answer of /stats (the state of the optional inputs of the process).
	ExtraStats func() map[string]any
}

type Server struct {
	collector *collector.Collector
	mux       *http.ServeMux
	opts      Options
}

func New(c *collector.Collector) *Server {
	return NewWithOptions(c, Options{})
}

func NewWithOptions(c *collector.Collector, opts Options) *Server {
	if opts.MaxBodyBytes <= 0 {
		opts.MaxBodyBytes = DefaultMaxBodyBytes
	}
	s := &Server{collector: c, mux: http.NewServeMux(), opts: opts}
	s.mux.HandleFunc("/ingest/can", s.handleIngestCAN)
	s.mux.HandleFunc("/ingest/ws", s.handleIngestWS)
	s.mux.HandleFunc("/stats", s.handleStats)
	s.mux.HandleFunc("/metrics", s.handleMetrics)
	s.mux.HandleFunc("/health", s.handleHealth)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

// authorized reports whether the request may use a write route. With no token
// configured everything is allowed; otherwise the bearer token must match, and
// the comparison takes the same time whatever prefix matched.
func (s *Server) authorized(r *http.Request) bool {
	if s.opts.IdentityKey != nil {
		return s.identityAllowed(r, true, s.opts.Token)
	}
	return bearerMatches(r, s.opts.Token)
}

// identityAllowed is the rule with the identity of the SERVER on: one of the own tokens given, or a valid signed token of the SERVER (any role reads, admin or
// operator changes). Nothing else, and never open.
func (s *Server) identityAllowed(r *http.Request, write bool, own ...string) bool {
	scheme, presented, found := strings.Cut(r.Header.Get("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return false
	}
	presented = strings.TrimSpace(presented)
	for _, token := range own {
		if token != "" && subtle.ConstantTimeCompare([]byte(presented), []byte(token)) == 1 {
			return true
		}
	}
	identity, err := VerifyServerToken(presented, s.opts.IdentityKey, time.Now())
	if err != nil {
		return false
	}
	return !write || identity.CanWrite()
}

// bearerMatches is true when expected is empty (nothing to check) or the request carries it as a
// bearer token.
func bearerMatches(r *http.Request, expected string) bool {
	if expected == "" {
		return true
	}
	scheme, presented, found := strings.Cut(r.Header.Get("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(presented), []byte(expected)) == 1
}

// guardRead checks the optional metrics token of the two read routes; it returns false after
// answering 401 itself.
func (s *Server) guardRead(w http.ResponseWriter, r *http.Request) bool {
	if s.opts.IdentityKey != nil {
		if s.identityAllowed(r, false, s.opts.MetricsToken) {
			return true
		}
	} else if bearerMatches(r, s.opts.MetricsToken) {
		return true
	}
	w.Header().Set("WWW-Authenticate", "Bearer")
	writeError(w, http.StatusUnauthorized, errors.New("a valid bearer token is required"))
	return false
}

// guardIngest runs the checks every write route shares: the method, the token
// and the body cap. It returns false after writing the response itself.
func (s *Server) guardIngest(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeError(w, http.StatusMethodNotAllowed, errors.New("use POST"))
		return false
	}
	if !s.authorized(r) {
		w.Header().Set("WWW-Authenticate", "Bearer")
		writeError(w, http.StatusUnauthorized, errors.New("a valid bearer token is required"))
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, s.opts.MaxBodyBytes)
	return true
}

// bodyError maps a failed body read to 413 when the cap was hit and to 400
// for any other malformed body.
func bodyError(w http.ResponseWriter, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeError(w, http.StatusRequestEntityTooLarge, fmt.Errorf("the body may be at most %d bytes", tooLarge.Limit))
		return
	}
	writeError(w, http.StatusBadRequest, err)
}

// canFrameRequest mirrors one CAN frame for JSON transport - real
// hardware delivers raw bytes on the wire, but there is no real bus to
// listen to in this environment (see the package doc comment), so the
// HTTP layer is the honest stand-in.
type canFrameRequest struct {
	ArbitrationID uint32 `json:"arbitrationId"`
	Data          []byte `json:"data"` // base64 in JSON, per encoding/json's []byte convention
}

func (s *Server) handleIngestCAN(w http.ResponseWriter, r *http.Request) {
	if !s.guardIngest(w, r) {
		return
	}
	var req canFrameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		bodyError(w, err)
		return
	}
	if err := s.collector.IngestCAN(req.ArbitrationID, req.Data); err != nil {
		if errors.Is(err, buffer.ErrFull) {
			writeError(w, http.StatusServiceUnavailable, err)
			return
		}
		if errors.Is(err, collector.ErrDuplicate) {
			writeJSON(w, http.StatusOK, map[string]string{"status": "duplicate"})
			return
		}
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "buffered"})
}

func (s *Server) handleIngestWS(w http.ResponseWriter, r *http.Request) {
	if !s.guardIngest(w, r) {
		return
	}
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		bodyError(w, err)
		return
	}
	if err := s.collector.IngestWS(raw); err != nil {
		if errors.Is(err, buffer.ErrFull) {
			writeError(w, http.StatusServiceUnavailable, err)
			return
		}
		if errors.Is(err, collector.ErrDuplicate) {
			writeJSON(w, http.StatusOK, map[string]string{"status": "duplicate"})
			return
		}
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "buffered"})
}

// handleHealth is the uniform GET /health of the family: closed by default, and when opened it names the service and its version and
// nothing else (no path, no configuration, no secret).
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeError(w, http.StatusMethodNotAllowed, errors.New("use GET"))
		return
	}
	if !s.opts.HealthOpen {
		writeError(w, http.StatusNotFound, errors.New("not found"))
		return
	}
	if s.opts.IdentityKey != nil {
		if !s.identityAllowed(r, false, s.opts.Token, s.opts.MetricsToken) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeError(w, http.StatusUnauthorized, errors.New("a valid identity is required"))
			return
		}
	} else if !isLoopback(r.RemoteAddr) && !s.presentsAToken(r) {
		w.Header().Set("WWW-Authenticate", "Bearer")
		writeError(w, http.StatusUnauthorized, errors.New("a valid bearer token is required"))
		return
	}
	service := s.opts.Service
	if service == "" {
		service = "hydra-umc-telemetry-collector"
	}
	version := s.opts.Version
	if version == "" {
		version = "unknown"
	}
	status := "ok"
	if s.collector.Degraded() {
		// still 200: the process is alive and accepting; restarting it would not bring the sink back
		status = "degraded"
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": status, "service": service, "version": version})
}

// presentsAToken is true when the request carries one of the tokens the collector has; a collector with no token never accepts it.
func (s *Server) presentsAToken(r *http.Request) bool {
	for _, token := range []string{s.opts.Token, s.opts.MetricsToken} {
		if token != "" && bearerMatches(r, token) {
			return true
		}
	}
	return false
}

// isLoopback reports whether the remote address of a request is on this machine.
func isLoopback(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	if i := strings.IndexByte(host, '%'); i >= 0 {
		host = host[:i]
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeError(w, http.StatusMethodNotAllowed, errors.New("use GET"))
		return
	}
	if !s.guardRead(w, r) {
		return
	}
	stats := s.collector.Stats()
	answer := map[string]any{
		"evicted":           stats.Evicted,
		"lastFlushMs":       stats.LastFlushMs,
		"maxFlushMs":        stats.MaxFlushMs,
		"oldestSampleAgeMs": stats.OldestSampleAgeMs,
		"spooled":           stats.Spooled,
		"spoolPending":      stats.SpoolPending,
		"spoolBytes":        stats.SpoolBytes,
		"spoolDamaged":      stats.SpoolDamaged,

		"deliveryFailing":    stats.DeliveryFailing,
		"lastFlushError":     stats.LastFlushError,
		"lastFlushErrorAtMs": stats.LastFlushErrorAtMs,

		"ingested":          stats.Ingested,
		"ingestErrors":      stats.IngestErrors,
		"duplicates":        stats.Duplicates,
		"flushed":           stats.Flushed,
		"flushErrors":       stats.FlushErrors,
		"invalidDataErrors": stats.InvalidDataErrors,
		"transportErrors":   stats.TransportErrors,
		"dropped":           stats.Dropped,
		"quarantined":       stats.Quarantined,
		"producerResets":    stats.Resets,
		"producers":         stats.Sources,
		"inFlight":          stats.InFlight,
		"bufferLen":         s.collector.BufferLen(),
		"bufferCap":         s.collector.BufferCap(),
		"downsampled":       stats.Downsampled,
		"aggregates":        stats.Aggregates,
		"lateBuckets":       stats.LateBuckets,
		"aggregateBacklog":  stats.AggregateBacklog,
	}
	if s.opts.ExtraStats != nil {
		for key, value := range s.opts.ExtraStats() {
			if _, taken := answer[key]; !taken {
				answer[key] = value
			}
		}
	}
	writeJSON(w, http.StatusOK, answer)
}

// promMetric is one line of this handler's own real, static metric
// catalog - Name/Help/Kind are fixed per metric (Prometheus requires the
// same metric to always carry the same HELP/TYPE across scrapes), Value
// is read fresh from collector.Stats()/BufferLen()/BufferCap() every
// request, the same live counters GET /stats above already exposes -
// this is a second real encoding of that same already-tracked data, not
// a second, independently-maintained counting path.
type promMetric struct {
	Name  string
	Help  string
	Kind  string // "counter" or "gauge"
	Value int64
}

// handleMetrics serves the same live counters GET /stats does, in real
// Prometheus text exposition format (https://prometheus.io/docs/instrumenting/exposition_formats/)
// so a real Prometheus (or any OpenMetrics-compatible scraper) can poll
// this collector directly - no separate exporter process, no dependency
// added (stdlib fmt.Fprintf only, matching this package's own
// no-framework convention). Dropped/Quarantined in particular are the
// real ingestion/drop-rate signal this project's own buffer.Ring and
// FlushOnce already compute (see collector.go's own Stats() doc
// comments) - this handler only formats and exposes them, it does not
// recompute or re-derive either count.
func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeError(w, http.StatusMethodNotAllowed, errors.New("use GET"))
		return
	}
	if !s.guardRead(w, r) {
		return
	}
	stats := s.collector.Stats()
	const prefix = "hydra_umc_telemetry_collector_"
	metrics := []promMetric{
		{prefix + "ingested_total", "Samples successfully parsed and buffered.", "counter", stats.Ingested},
		{prefix + "ingest_errors_total", "Raw messages that failed to parse (CAN frame or WS/HTTP JSON).", "counter", stats.IngestErrors},
		{prefix + "duplicates_total", "Samples rejected as an already-seen (sourceId, sequence) pair.", "counter", stats.Duplicates},
		{prefix + "flushed_total", "Samples successfully written to the sink.", "counter", stats.Flushed},
		{prefix + "flush_errors_total", "Flush attempts (batches) that failed for any reason.", "counter", stats.FlushErrors},
		{prefix + "invalid_data_errors_total", "Flush failures where the sink permanently rejected the sample's own content (not retryable by resending the same bytes).", "counter", stats.InvalidDataErrors},
		{prefix + "transport_errors_total", "Flush failures from a transport-level problem (network, timeout, 5xx) - retrying may help.", "counter", stats.TransportErrors},
		{prefix + "dropped_total", "Samples permanently lost because a requeue outran the ring buffer's own bounded capacity.", "counter", stats.Dropped},
		{prefix + "quarantined_total", "Samples permanently discarded because the sink rejected their exact content as invalid (never retried).", "counter", stats.Quarantined},
		{prefix + "producer_resets_total", "Producers whose sequence counter started over (a restart); their new samples were accepted.", "counter", stats.Resets},
		{prefix + "producers", "Producers the duplicate check currently remembers (bounded).", "gauge", int64(stats.Sources)},
		{prefix + "evicted_total", "Queued samples dropped to make room for a more important one (only with a priority policy).", "counter", stats.Evicted},
		{prefix + "spooled_total", "Samples written to the disk spool during a sink outage.", "counter", stats.Spooled},
		{prefix + "spool_pending", "Spooled samples not delivered yet.", "gauge", int64(stats.SpoolPending)},
		{prefix + "spool_bytes", "Bytes of undelivered data in the disk spool.", "gauge", stats.SpoolBytes},
		{prefix + "last_flush_milliseconds", "How long the last delivery of a batch to the sink took.", "gauge", stats.LastFlushMs},
		{prefix + "max_flush_milliseconds", "How long the slowest delivery of a batch to the sink took.", "gauge", stats.MaxFlushMs},
		{prefix + "oldest_sample_age_milliseconds", "Age, by its own timestamp, of the sample that has waited longest in the buffer (0 when empty).", "gauge", stats.OldestSampleAgeMs},
		{prefix + "in_flight", "Buffer slots held by a batch that is being delivered.", "gauge", int64(stats.InFlight)},
		{prefix + "buffer_length", "Samples currently sitting in the ring buffer, waiting to be flushed.", "gauge", int64(s.collector.BufferLen())},
		{prefix + "downsampled_total", "Samples folded into a bucket by a downsampling rule.", "counter", stats.Downsampled},
		{prefix + "aggregates_total", "Buckets that left a downsampling rule as one sample.", "counter", stats.Aggregates},
		{prefix + "aggregate_backlog", "Closed buckets waiting for room in the buffer.", "gauge", int64(stats.AggregateBacklog)},
		{prefix + "buffer_capacity", "The ring buffer's own fixed maximum capacity.", "gauge", int64(s.collector.BufferCap())},
	}

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	for _, m := range metrics {
		fmt.Fprintf(w, "# HELP %s %s\n# TYPE %s %s\n%s %d\n", m.Name, m.Help, m.Name, m.Kind, m.Name, m.Value)
	}
}
