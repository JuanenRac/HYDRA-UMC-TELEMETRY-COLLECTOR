// HYDRA-UMC-TELEMETRY-COLLECTOR - spool/spool.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0 - see LICENSE
//
// A small on-disk queue for the samples a long sink outage would otherwise fill the
// in-memory buffer with. When the sink fails, the collector appends the batch here (one
// JSON object per line) and keeps accepting new samples; when the sink answers again the
// spool is replayed before anything newer. The spool is optional (the collector starts
// without one) and bounded by a byte budget: a spool that is full refuses the append and
// the collector falls back to keeping the batch in memory, exactly as it does without a
// spool.
//
// Delivery is at least once: if the process stops after a batch was delivered but before
// the spool recorded it, the batch is delivered again after the restart. HYDRA-UMC-DATALAKE
// stores a point once per (source, kind, field, timestamp), so a repeat replaces itself.
//
// How far the spool was delivered is kept in a second file (`<spool>.offset`), and the part
// already delivered is cut off once it is as large as what is still waiting, so a sink that
// fails now and then under constant traffic does not make the file grow without end.
package spool

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/JuanenRac/HYDRA-UMC-TELEMETRY-COLLECTOR/telemetry"
)

// ErrFull means the spool has no room left in its byte budget.
var ErrFull = errors.New("spool: full")

// compactAtLeast is the least delivered data worth cutting off (a smaller budget cuts at a quarter of it).
const compactAtLeast = 64 * 1024

// Entry is one spooled sample and the offset just after its line, which Ack takes.
type Entry struct {
	Sample telemetry.Sample
	End    int64
}

// syncFile and syncDir put what was written on the disk itself; the tests watch them.
var (
	syncFile = func(f *os.File) error { return f.Sync() }
	syncDir  = func(path string) error {
		d, err := os.Open(path)
		if err != nil {
			return err
		}
		defer d.Close()
		// not every system lets a folder be synced; what matters there is the file, synced before
		_ = d.Sync()
		return nil
	}
)

// writeSynced writes a whole file and does not answer until it is on the disk.
func writeSynced(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return err
	}
	_, werr := file.Write(data)
	if werr == nil {
		werr = syncFile(file)
	}
	return errors.Join(werr, file.Close())
}

// File is a spool kept in a single file.
type File struct {
	mu       sync.Mutex
	path     string
	maxBytes int64
	size     int64 // bytes in the file
	read     int64 // offset of the first line not yet delivered
	pending  int   // lines between read and size
	base     int64 // bytes cut off the front so far: the offsets given out count them, so they stay good after a cut
	damaged  int64 // lines that were not a sample and were discarded
	counted  int64 // offset (with base) up to which damaged lines were counted
}

// Damaged is how many lines of the file were not a sample and were discarded.
func (f *File) Damaged() int64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.damaged
}

// Open opens (or creates) the spool at path, limited to maxBytes of unsent data. What a
// previous run left in the file is kept and will be replayed.
func Open(path string, maxBytes int64) (*File, error) {
	if maxBytes <= 0 {
		return nil, errors.New("spool: the byte budget must be positive")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, fmt.Errorf("spool: %w", err)
	}
	f := &File{path: path, maxBytes: maxBytes}
	// A file that cannot be written (a service unit with a read-only disk) is said now, not at the first outage.
	probe, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o640)
	if err != nil {
		return nil, fmt.Errorf("spool: cannot write %s: %w", path, err)
	}
	if err := probe.Close(); err != nil {
		return nil, fmt.Errorf("spool: cannot write %s: %w", path, err)
	}
	data, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return f, nil
	case err != nil:
		return nil, fmt.Errorf("spool: %w", err)
	}
	// A crash can leave a half-written last line: cut the file back to the last complete line.
	if i := bytes.LastIndexByte(data, '\n'); i < len(data)-1 {
		data = data[:i+1]
		// cut in place: rewriting the whole file would lose all of it if the machine stopped again while writing
		if err := os.Truncate(path, int64(len(data))); err != nil {
			return nil, fmt.Errorf("spool: %w", err)
		}
	}
	f.size = int64(len(data))
	f.read = savedOffset(path, data)
	f.pending = bytes.Count(data[f.read:], []byte{'\n'})
	return f, nil
}

// savedOffset is how far an earlier run got, or 0 (replay everything) when what is written down does not fit the file.
func savedOffset(path string, data []byte) int64 {
	raw, err := os.ReadFile(path + ".offset")
	if err != nil {
		return 0
	}
	at, err := strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 64)
	if err != nil || at <= 0 || at > int64(len(data)) || data[at-1] != '\n' {
		return 0
	}
	return at
}

// saveOffset writes the offset down; it is replaced whole, never half written.
func (f *File) saveOffset(at int64) error {
	temp := f.path + ".offset.tmp"
	if err := os.WriteFile(temp, []byte(strconv.FormatInt(at, 10)+"\n"), 0o640); err != nil {
		return err
	}
	return os.Rename(temp, f.path+".offset")
}

// Pending is how many spooled samples have not been delivered.
func (f *File) Pending() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.pending
}

// Bytes is how much unsent data the spool holds.
func (f *File) Bytes() int64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.size - f.read
}

// Append adds the samples at the end of the spool, all or none. It returns ErrFull when the
// byte budget would be exceeded.
func (f *File) Append(samples []telemetry.Sample) error {
	if len(samples) == 0 {
		return nil
	}
	var buf bytes.Buffer
	for _, s := range samples {
		line, err := json.Marshal(s)
		if err != nil {
			return fmt.Errorf("spool: %w", err)
		}
		buf.Write(line)
		buf.WriteByte('\n')
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.resyncLocked()
	if f.size-f.read+int64(buf.Len()) > f.maxBytes {
		return ErrFull
	}
	file, err := os.OpenFile(f.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o640)
	if err != nil {
		return fmt.Errorf("spool: %w", err)
	}
	n, werr := file.Write(buf.Bytes())
	if werr == nil {
		// counted as kept only once it would survive a power cut
		werr = syncFile(file)
	}
	cerr := file.Close()
	if werr != nil || cerr != nil || n != buf.Len() {
		// a partial write would leave a torn line: cut it off again
		_ = os.Truncate(f.path, f.size)
		return fmt.Errorf("spool: write failed: %v %v", werr, cerr)
	}
	f.size += int64(n)
	f.pending += len(samples)
	return nil
}

// resyncLocked follows a spool file that was removed or cut outside this process: the offsets kept here would point past its end and
// nothing would be delivered again. What is left is replayed from its start (delivery is at least once) up to its last complete line.
func (f *File) resyncLocked() {
	if f.size == 0 {
		return
	}
	info, err := os.Stat(f.path)
	if err == nil && info.Size() >= f.size {
		return
	}
	var data []byte
	if err == nil {
		data, err = os.ReadFile(f.path)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return // not readable now: try again at the next call
	}
	whole := bytes.LastIndexByte(data, '\n') + 1
	if f.saveOffset(0) != nil {
		return
	}
	if whole < len(data) && os.Truncate(f.path, int64(whole)) != nil {
		return
	}
	f.base += f.size
	f.size, f.read, f.pending = int64(whole), 0, bytes.Count(data[:whole], []byte{'\n'})
}

// Next returns up to max undelivered samples, oldest first, without removing them. A line that
// is not a valid sample (a damaged file) is skipped and counted as delivered by Ack.
func (f *File) Next(max int) ([]Entry, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.resyncLocked()
	if max <= 0 || f.read >= f.size {
		return nil, nil
	}
	file, err := os.Open(f.path)
	if err != nil {
		return nil, fmt.Errorf("spool: %w", err)
	}
	defer file.Close()
	if _, err := file.Seek(f.read, io.SeekStart); err != nil {
		return nil, fmt.Errorf("spool: %w", err)
	}
	reader := bufio.NewReader(io.LimitReader(file, f.size-f.read))
	offset := f.read
	var out []Entry
	for len(out) < max {
		line, err := reader.ReadBytes('\n')
		if len(line) > 0 && line[len(line)-1] == '\n' {
			offset += int64(len(line))
			var s telemetry.Sample
			if json.Unmarshal(bytes.TrimSpace(line), &s) == nil && s.ValidateStored() == nil {
				out = append(out, Entry{Sample: s, End: f.base + offset})
			} else if f.base+offset > f.counted {
				// the clock is not asked again (see ValidateStored): only a line that is not a sample is damaged
				f.damaged++
				f.counted = f.base + offset
			}
		}
		if err != nil {
			break
		}
	}
	if len(out) == 0 && offset > f.read {
		// only damaged lines were left: drop them so they can never block the queue
		f.ackLocked(f.base + offset)
	}
	return out, nil
}

// Ack records that everything up to the offset (an Entry.End) was delivered or discarded. When
// the spool is empty again the file is truncated.
func (f *File) Ack(end int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ackLocked(end)
}

func (f *File) ackLocked(end int64) {
	end -= f.base
	if end <= f.read {
		return
	}
	if end > f.size {
		end = f.size
	}
	// the lines being acknowledged are the ones between the old and the new offset (a small region)
	region := make([]byte, end-f.read)
	if file, err := os.Open(f.path); err == nil {
		n, _ := file.ReadAt(region, f.read)
		file.Close()
		f.pending -= bytes.Count(region[:n], []byte{'\n'})
	}
	if f.pending < 0 {
		f.pending = 0
	}
	f.read = end
	if f.read >= f.size {
		// the offset goes to 0 first: a stop between the two replays what was delivered, never skips what was not
		if f.saveOffset(0) == nil {
			if err := os.Truncate(f.path, 0); err == nil {
				f.base += f.size
				f.size, f.read, f.pending = 0, 0, 0
				return
			}
		}
	} else if f.read >= f.size-f.read && f.read >= min(compactAtLeast, f.maxBytes/4) && f.compactLocked() {
		return
	}
	_ = f.saveOffset(f.read) // a failure only means more is replayed after a restart
}

// compactLocked rewrites the file with what is still waiting. False when it could not, and the file is as it was.
func (f *File) compactLocked() bool {
	data, err := os.ReadFile(f.path)
	if err != nil || int64(len(data)) < f.size {
		return false
	}
	temp := f.path + ".compact"
	if writeSynced(temp, data[f.read:f.size]) != nil || f.saveOffset(0) != nil || os.Rename(temp, f.path) != nil {
		_ = os.Remove(temp)
		return false
	}
	_ = syncDir(filepath.Dir(f.path))
	f.base += f.read
	f.size, f.read = f.size-f.read, 0
	return true
}
