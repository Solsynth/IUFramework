package logger

import (
	"bytes"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLevelsFieldsAndScopes(t *testing.T) {
	var buf bytes.Buffer
	sink := NewSink(&buf)
	sink.SetLevel(LevelInfo)

	root := &Logger{sink: sink, scope: "maidcafe"}
	sub := root.Scope("ssh")

	root.Debug("ignored", "step", 1)
	sub.Info("forward opened", "port", 8747, "addr", "127.0.0.1:50000")
	sub.Error("probe failed", "err", errors.New("exit 127"))

	entries := sink.Entries()
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d: %+v", len(entries), entries)
	}
	if entries[0].Scope != "maidcafe.ssh" || entries[0].Level != LevelInfo {
		t.Fatalf("unexpected entry[0]: %+v", entries[0])
	}
	out := buf.String()
	for _, want := range []string{"INFO [maidcafe.ssh] forward opened port=8747 addr=127.0.0.1:50000", `ERROR [maidcafe.ssh] probe failed err="exit 127"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "ignored") {
		t.Fatalf("debug message should have been filtered:\n%s", out)
	}
}

func TestBufferLimitAndSubscribe(t *testing.T) {
	var buf bytes.Buffer
	sink := NewSink(&buf)
	sink.SetBufferSize(2)
	var seen []string
	unsub := sink.Subscribe(func(e Entry) { seen = append(seen, e.Message) })
	defer unsub()

	sink.Emit(Entry{Level: LevelInfo, Message: "one"})
	sink.Emit(Entry{Level: LevelInfo, Message: "two"})
	sink.Emit(Entry{Level: LevelInfo, Message: "three"})

	got := sink.Entries()
	if len(got) != 2 || got[0].Message != "two" || got[1].Message != "three" {
		t.Fatalf("buffer = %+v", got)
	}
	if len(seen) != 3 || seen[2] != "three" {
		t.Fatalf("seen = %v", seen)
	}
	unsub()
	sink.Emit(Entry{Level: LevelInfo, Message: "four"})
	if len(seen) != 3 {
		t.Fatalf("unsubscribe failed: %v", seen)
	}
}

func TestFileRotationAndStdLogBridge(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	var console bytes.Buffer
	sink := NewSink(&console)
	if err := sink.OpenFile(path, 60); err != nil {
		t.Fatal(err)
	}
	defer sink.CloseFile()

	restore := sink.BridgeStdLog("app")
	defer restore()

	log.Printf("iuf: layout warning")
	log.Printf("maidcafe: discovered config via mcc info --json")

	entries := sink.Entries()
	if len(entries) != 2 {
		t.Fatalf("entries = %+v", entries)
	}
	if entries[0].Scope != "iuf" || entries[0].Level != LevelWarn {
		t.Fatalf("entry[0] = %+v", entries[0])
	}
	if entries[1].Scope != "maidcafe" || entries[1].Level != LevelInfo {
		t.Fatalf("entry[1] = %+v", entries[1])
	}
	if _, err := os.Stat(path + ".1"); err != nil {
		t.Fatalf("expected rotated file %s.1: %v", path, err)
	}
}
