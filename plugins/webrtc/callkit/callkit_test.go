package callkit

import (
	"testing"
)

func TestParseCall(t *testing.T) {
	t.Run("direct room snake_case", func(t *testing.T) {
		raw := []byte(`{
			"uuid": "ABCDEF01-2345-6789-ABCD-EF0123456789",
			"room_id": "room-1",
			"caller_name": "Alice",
			"caller_id": "alice",
			"room_type": 1,
			"has_video": true
		}`)
		c, ok := ParseCall(raw)
		if !ok {
			t.Fatal("expected ParseCall to succeed")
		}
		if c.UUID != "abcdef01-2345-6789-abcd-ef0123456789" {
			t.Fatalf("unexpected uuid: %q", c.UUID)
		}
		if c.RoomID != "room-1" || c.CallerName != "Alice" || c.Handle != "alice" || !c.HasVideo {
			t.Fatalf("unexpected call: %+v", c)
		}
	})

	t.Run("group room scope/slug nested meta", func(t *testing.T) {
		raw := []byte(`{
			"meta": {
				"roomId": "room-2",
				"callerName": "Team Call",
				"room_type": 2,
				"room_scope": "solar",
				"room_slug": "dev",
				"has_video": "1"
			}
		}`)
		c, ok := ParseCall(raw)
		if !ok {
			t.Fatal("expected ParseCall to succeed")
		}
		if c.Handle != "solar/dev" || !c.HasVideo || c.CallerName != "Team Call" {
			t.Fatalf("unexpected call: %+v", c)
		}
	})

	t.Run("empty payload rejected", func(t *testing.T) {
		if _, ok := ParseCall([]byte(`{"aps":{"alert":"hi"}}`)); ok {
			t.Fatal("expected ParseCall to reject payload without room/uuid")
		}
		if _, ok := ParseCall([]byte(`not json`)); ok {
			t.Fatal("expected ParseCall to reject invalid json")
		}
	})
}

func TestDecodeCallJSON(t *testing.T) {
	c, ok := decodeCallJSON([]byte(`{"uuid":"AA-BB","roomId":"r1","callerName":"Bob","hasVideo":true,"outgoing":true}`))
	if !ok {
		t.Fatal("expected decodeCallJSON to succeed")
	}
	if c.UUID != "aa-bb" || c.RoomID != "r1" || c.CallerName != "Bob" || !c.HasVideo || !c.Outgoing {
		t.Fatalf("unexpected decoded call: %+v", c)
	}
}
