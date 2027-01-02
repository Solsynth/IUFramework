// Package logger provides a lightweight, structured, leveled logger for IUF
// apps and plugins with an in-memory ring buffer, live subscribers, optional
// file output, and a bridge for standard-library log messages.
//
// It is opt-in and uses only the Go standard library so apps that do not import
// it pay nothing in binary size.
package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Level ranks the severity of a log entry.
type Level int

const (
	LevelDebug Level = iota - 1
	LevelInfo
	LevelWarn
	LevelError
)

// String returns the short uppercase name for l.
func (l Level) String() string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	default:
		return fmt.Sprintf("LEVEL(%d)", int(l))
	}
}

// ParseLevel parses debug, info, warn/warning, or error (case-insensitive).
func ParseLevel(s string) (Level, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return LevelDebug, true
	case "info":
		return LevelInfo, true
	case "warn", "warning":
		return LevelWarn, true
	case "error", "err":
		return LevelError, true
	default:
		return LevelInfo, false
	}
}

// Field is a single structured key/value pair attached to an Entry.
type Field struct {
	Key   string
	Value any
}

// Entry is one recorded log line.
type Entry struct {
	Time    time.Time
	Level   Level
	Scope   string
	Message string
	Fields  []Field
}

// Format renders e as a single human-readable line.
func (e Entry) Format() string {
	var b strings.Builder
	b.WriteString(e.Time.Format("15:04:05.000"))
	b.WriteByte(' ')
	b.WriteString(e.Level.String())
	if e.Scope != "" {
		b.WriteString(" [")
		b.WriteString(e.Scope)
		b.WriteByte(']')
	}
	b.WriteByte(' ')
	b.WriteString(e.Message)
	for _, f := range e.Fields {
		b.WriteByte(' ')
		b.WriteString(f.Key)
		b.WriteByte('=')
		b.WriteString(formatValue(f.Value))
	}
	return b.String()
}

func formatValue(v any) string {
	switch x := v.(type) {
	case string:
		if strings.ContainsAny(x, " \t\n\r=\"") || x == "" {
			return strconv.Quote(x)
		}
		return x
	case error:
		if x == nil {
			return "<nil>"
		}
		return strconv.Quote(x.Error())
	default:
		return fmt.Sprint(x)
	}
}

const defaultBufferSize = 512

// Sink receives every entry passing the logger's level filter.
type Sink struct {
	mu      sync.Mutex
	level   Level
	out     io.Writer
	file    *os.File
	fileMax int64
	fileLen int64
	buf     []Entry
	maxBuf  int
	subs    map[int]func(Entry)
	nextSub int
}

// NewSink creates a Sink writing formatted entries to out (os.Stderr if nil).
// Reads IUF_LOG if set to a valid level name.
func NewSink(out io.Writer) *Sink {
	if out == nil {
		out = os.Stderr
	}
	lvl := LevelInfo
	if raw := os.Getenv("IUF_LOG"); raw != "" {
		if parsed, ok := ParseLevel(raw); ok {
			lvl = parsed
		}
	}
	return &Sink{
		level:  lvl,
		out:    out,
		maxBuf: defaultBufferSize,
		subs:   map[int]func(Entry){},
	}
}

var defaultSink = NewSink(os.Stderr)

// Default returns the process-wide default Sink.
func Default() *Sink { return defaultSink }

// Scope returns a Logger tagged with scope using the default Sink.
func Scope(scope string) *Logger {
	return &Logger{sink: defaultSink, scope: strings.TrimSpace(scope)}
}

// SetLevel sets the minimum level emitted by s.
func (s *Sink) SetLevel(lvl Level) {
	s.mu.Lock()
	s.level = lvl
	s.mu.Unlock()
}

// Level returns the current minimum level of s.
func (s *Sink) Level() Level {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.level
}

// SetOutput replaces the writer sink (pass io.Discard to silence console output).
func (s *Sink) SetOutput(w io.Writer) {
	s.mu.Lock()
	if w == nil {
		w = io.Discard
	}
	s.out = w
	s.mu.Unlock()
}

// SetBufferSize sets how many recent entries are retained in memory.
func (s *Sink) SetBufferSize(n int) {
	if n < 0 {
		n = 0
	}
	s.mu.Lock()
	s.maxBuf = n
	if len(s.buf) > n {
		s.buf = append([]Entry(nil), s.buf[len(s.buf)-n:]...)
	}
	s.mu.Unlock()
}

// OpenFile mirrors entries to path, rotating to path+".1" once the file
// exceeds maxBytes (0 disables rotation). Call CloseFile to release the handle.
func (s *Sink) OpenFile(path string, maxBytes int64) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	var size int64
	if info, err := f.Stat(); err == nil {
		size = info.Size()
	}
	s.mu.Lock()
	old := s.file
	s.file = f
	s.fileMax = maxBytes
	s.fileLen = size
	s.mu.Unlock()
	if old != nil {
		_ = old.Close()
	}
	return nil
}

// CloseFile closes the active file sink, if any.
func (s *Sink) CloseFile() error {
	s.mu.Lock()
	f := s.file
	s.file = nil
	s.fileLen = 0
	s.mu.Unlock()
	if f != nil {
		return f.Close()
	}
	return nil
}

// Subscribe registers fn to receive new entries after they are recorded and
// returns an unsubscribe function. Subscribers run without holding the lock.
func (s *Sink) Subscribe(fn func(Entry)) func() {
	if fn == nil {
		return func() {}
	}
	s.mu.Lock()
	id := s.nextSub
	s.nextSub++
	s.subs[id] = fn
	s.mu.Unlock()
	return func() {
		s.mu.Lock()
		delete(s.subs, id)
		s.mu.Unlock()
	}
}

// Entries returns a snapshot of retained entries oldest-first.
func (s *Sink) Entries() []Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Entry, len(s.buf))
	copy(out, s.buf)
	return out
}

// Clear drops all entries from the in-memory buffer.
func (s *Sink) Clear() {
	s.mu.Lock()
	s.buf = nil
	s.mu.Unlock()
}

// Emit records e if e.Level meets the sink's minimum level.
func (s *Sink) Emit(e Entry) {
	if e.Time.IsZero() {
		e.Time = time.Now()
	}
	s.mu.Lock()
	if e.Level < s.level {
		s.mu.Unlock()
		return
	}
	line := e.Format() + "\n"
	if s.maxBuf > 0 {
		s.buf = append(s.buf, e)
		if len(s.buf) > s.maxBuf {
			s.buf = append([]Entry(nil), s.buf[len(s.buf)-s.maxBuf:]...)
		}
	}
	out := s.out
	if out != nil {
		_, _ = io.WriteString(out, line)
	}
	if s.file != nil {
		n, _ := io.WriteString(s.file, line)
		s.fileLen += int64(n)
		if s.fileMax > 0 && s.fileLen >= s.fileMax {
			name := s.file.Name()
			_ = s.file.Close()
			_ = os.Rename(name, name+".1")
			if next, err := os.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644); err == nil {
				s.file = next
				s.fileLen = 0
			} else {
				s.file = nil
				s.fileLen = 0
			}
		}
	}
	var listeners []func(Entry)
	if len(s.subs) > 0 {
		listeners = make([]func(Entry), 0, len(s.subs))
		for _, fn := range s.subs {
			listeners = append(listeners, fn)
		}
	}
	s.mu.Unlock()
	for _, fn := range listeners {
		fn(e)
	}
}

// BridgeStdLog redirects the standard library log package into s under scope.
// Returns a restore function that puts the previous output and flags back.
func (s *Sink) BridgeStdLog(scope string) func() {
	prevOut := log.Writer()
	prevFlags := log.Flags()
	prevPrefix := log.Prefix()
	log.SetFlags(0)
	log.SetPrefix("")
	log.SetOutput(stdBridgeWriter{sink: s, scope: strings.TrimSpace(scope)})
	return func() {
		log.SetOutput(prevOut)
		log.SetFlags(prevFlags)
		log.SetPrefix(prevPrefix)
	}
}

type stdBridgeWriter struct {
	sink  *Sink
	scope string
}

func (w stdBridgeWriter) Write(p []byte) (int, error) {
	msg := strings.TrimRight(string(p), "\r\n")
	if msg != "" {
		level := LevelInfo
		scope := w.scope
		if rest, ok := strings.CutPrefix(msg, "iuf: "); ok {
			scope = "iuf"
			msg = rest
			level = LevelWarn
		} else if rest, ok := strings.CutPrefix(msg, "maidcafe: "); ok {
			scope = "maidcafe"
			msg = rest
		}
		w.sink.Emit(Entry{
			Time:    time.Now(),
			Level:   level,
			Scope:   scope,
			Message: msg,
		})
	}
	return len(p), nil
}

// Logger writes scoped entries to a Sink.
type Logger struct {
	sink  *Sink
	scope string
}

// Scope returns a child logger with scope appended (e.g. "maidcafe.ssh").
func (l *Logger) Scope(child string) *Logger {
	child = strings.TrimSpace(child)
	if child == "" {
		return l
	}
	next := child
	if l.scope != "" {
		next = l.scope + "." + child
	}
	return &Logger{sink: l.sink, scope: next}
}

// Debug logs at LevelDebug with optional alternating key/value fields.
func (l *Logger) Debug(msg string, kv ...any) { l.log(LevelDebug, msg, kv) }

// Info logs at LevelInfo with optional alternating key/value fields.
func (l *Logger) Info(msg string, kv ...any) { l.log(LevelInfo, msg, kv) }

// Warn logs at LevelWarn with optional alternating key/value fields.
func (l *Logger) Warn(msg string, kv ...any) { l.log(LevelWarn, msg, kv) }

// Error logs at LevelError with optional alternating key/value fields.
func (l *Logger) Error(msg string, kv ...any) { l.log(LevelError, msg, kv) }

func (l *Logger) log(lvl Level, msg string, kv []any) {
	if l == nil || l.sink == nil {
		return
	}
	var fields []Field
	for i := 0; i < len(kv); i += 2 {
		key := fmt.Sprint(kv[i])
		var val any
		if i+1 < len(kv) {
			val = kv[i+1]
		}
		fields = append(fields, Field{Key: key, Value: val})
	}
	l.sink.Emit(Entry{
		Time:    time.Now(),
		Level:   lvl,
		Scope:   l.scope,
		Message: msg,
		Fields:  fields,
	})
}

// Top-level helpers operating on Default().
func Debug(msg string, kv ...any) { Scope("").Debug(msg, kv...) }
func Info(msg string, kv ...any)  { Scope("").Info(msg, kv...) }
func Warn(msg string, kv ...any)  { Scope("").Warn(msg, kv...) }
func Error(msg string, kv ...any) { Scope("").Error(msg, kv...) }
