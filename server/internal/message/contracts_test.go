package message

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func sampleSubmission() SubmitMessage {
	return SubmitMessage{
		EventID:   uuid.MustParse("11111111-1111-4111-8111-111111111111"),
		SenderID:  uuid.MustParse("22222222-2222-4222-8222-222222222222"),
		ChannelID: uuid.MustParse("33333333-3333-4333-8333-333333333333"),
		Content:   "hello",
	}
}

func TestSubmissionWireFormatAndRoundTrip(t *testing.T) {
	original := sampleSubmission()
	body, err := EncodeSubmission(original)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"type":"message.submit","payload":{"event_id":"11111111-1111-4111-8111-111111111111","sender_id":"22222222-2222-4222-8222-222222222222","channel_id":"33333333-3333-4333-8333-333333333333","content":"hello"}}`
	if string(body) != want {
		t.Fatalf("wire format\n got: %s\nwant: %s", body, want)
	}
	got, err := DecodeSubmission(body)
	if err != nil || got != original {
		t.Fatalf("round trip = %#v, %v; want %#v", got, err, original)
	}
}

func TestPersistedWireFormatAndRoundTrip(t *testing.T) {
	submitted := sampleSubmission()
	original := MessagePersisted{
		EventID: submitted.EventID, MessageID: 42, SenderID: submitted.SenderID,
		SenderName: "alice", ChannelID: submitted.ChannelID, Content: submitted.Content,
		SentAt: time.Date(2026, 10, 10, 12, 0, 0, 0, time.UTC),
	}
	body, err := EncodePersisted(original)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"type":"message.persisted","payload":{"event_id":"11111111-1111-4111-8111-111111111111","message_id":42,"sender_id":"22222222-2222-4222-8222-222222222222","sender_name":"alice","channel_id":"33333333-3333-4333-8333-333333333333","content":"hello","sent_at":"2026-10-10T12:00:00Z"}}`
	if string(body) != want {
		t.Fatalf("wire format\n got: %s\nwant: %s", body, want)
	}
	got, err := DecodePersisted(body)
	if err != nil || !reflect.DeepEqual(got, original) {
		t.Fatalf("round trip = %#v, %v; want %#v", got, err, original)
	}
	original.MessageID = 0
	if _, err := EncodePersisted(original); err == nil {
		t.Fatal("accepted a missing database ID")
	}
}

func TestRejectInvalidContracts(t *testing.T) {
	valid, err := EncodeSubmission(sampleSubmission())
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"unsupported type": strings.Replace(string(valid), SubmitType, "send_message", 1),
		"malformed UUID":   strings.Replace(string(valid), "11111111-1111-4111-8111-111111111111", "invalid", 1),
		"zero UUID":        strings.Replace(string(valid), "11111111-1111-4111-8111-111111111111", uuid.Nil.String(), 1),
		"empty content":    strings.Replace(string(valid), "hello", "", 1),
		"whitespace":       strings.Replace(string(valid), "hello", "   ", 1),
		"invalid UTF-8":    strings.Replace(string(valid), "hello", string([]byte{0xff}), 1),
		"oversized":        strings.Replace(string(valid), "hello", strings.Repeat("x", MaxContentBytes+1), 1),
		"unknown field":    strings.Replace(string(valid), `"content":"hello"`, `"content":"hello","sent_at":"2026-10-10"`, 1),
		"trailing JSON":    string(valid) + `{}`,
		"null payload":     `{"type":"message.submit","payload":null}`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := DecodeSubmission([]byte(body)); err == nil {
				t.Fatalf("accepted invalid contract: %s", body)
			}
		})
	}
	if err := ValidateContent(strings.Repeat("é", MaxContentBytes/2)); err != nil {
		t.Fatalf("rejected exact UTF-8 byte limit: %v", err)
	}
	if err := ValidateContent(strings.Repeat("é", MaxContentBytes/2+1)); err == nil {
		t.Fatal("limit counted characters rather than UTF-8 bytes")
	}
	if err := ValidateContent(string([]byte{0xff})); err == nil {
		t.Fatal("accepted invalid UTF-8")
	}
}
