// =============================================================================
// HYDRA-UMC-TELEMETRY-COLLECTOR - src/mqttin/packets_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0-or-later - see LICENSE
// =============================================================================

package mqttin

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func reader(data []byte) *bufio.Reader { return bufio.NewReader(bytes.NewReader(data)) }

func TestReadPacketSplitsTheTypeFromTheFlagsAndKeepsTheBody(t *testing.T) {
	kind, flags, body, err := readPacket(reader([]byte{0x32, 3, 1, 2, 3, 0xff}))
	if err != nil || kind != 3 || flags != 2 || !bytes.Equal(body, []byte{1, 2, 3}) {
		t.Fatalf("kind %d flags %d body %v err %v", kind, flags, body, err)
	}
}

func TestReadPacketReadsAPacketWithoutABodyAndALengthOfTwoBytes(t *testing.T) {
	if kind, _, body, err := readPacket(reader([]byte{0xd0, 0})); err != nil || kind != 13 || len(body) != 0 {
		t.Fatalf("kind %d body %v err %v", kind, body, err)
	}
	long := append([]byte{0x30, 0x80, 0x01}, bytes.Repeat([]byte{'x'}, 128)...)
	if _, _, body, err := readPacket(reader(long)); err != nil || len(body) != 128 {
		t.Fatalf("body %d err %v", len(body), err)
	}
}

func TestReadPacketReportsAStreamThatEndsAtEachPoint(t *testing.T) {
	for name, data := range map[string][]byte{
		"nothing":                nil,
		"only the first byte":    {0x30},
		"inside the length":      {0x30, 0x80},
		"inside the body":        {0x30, 5, 1, 2},
		"a body of none of five": {0x30, 5},
	} {
		if _, _, _, err := readPacket(reader(data)); err == nil {
			t.Fatalf("%s: expected an error", name)
		}
	}
	if _, _, _, err := readPacket(reader(nil)); !errors.Is(err, io.EOF) {
		t.Fatalf("an empty stream is io.EOF, got %v", err)
	}
}

func TestReadPacketRefusesALengthOfMoreThanFourBytes(t *testing.T) {
	_, _, _, err := readPacket(reader([]byte{0x30, 0x80, 0x80, 0x80, 0x80, 0x01}))
	if err == nil || !strings.Contains(err.Error(), "malformed packet length") {
		t.Fatalf("err = %v", err)
	}
}

func TestReadPacketRefusesAPacketAboveTheLimitBeforeReadingIt(t *testing.T) {
	over := encodeLength(MaxPacketBytes + 1)
	_, _, _, err := readPacket(reader(append([]byte{0x30}, over...)))
	if err == nil || !strings.Contains(err.Error(), "above the") {
		t.Fatalf("err = %v", err)
	}
	exact := append(append([]byte{0x30}, encodeLength(MaxPacketBytes)...), make([]byte, MaxPacketBytes)...)
	if _, _, body, err := readPacket(reader(exact)); err != nil || len(body) != MaxPacketBytes {
		t.Fatalf("a packet of exactly the limit is accepted, got %d bytes, err %v", len(body), err)
	}
}

func TestEncodeLengthRoundTripsThroughReadPacket(t *testing.T) {
	for _, n := range []int{0, 1, 127, 128, 16383, 16384, 100000} {
		packet := append(append([]byte{0x30}, encodeLength(n)...), make([]byte, n)...)
		_, _, body, err := readPacket(reader(packet))
		if err != nil || len(body) != n {
			t.Fatalf("length %d: got %d, err %v", n, len(body), err)
		}
	}
}

func TestParsePublishAtQoSZeroHasATopicAndAPayload(t *testing.T) {
	msg, id, qos, err := parsePublish(0x01, []byte{0, 1, 't', 'x', 'y'})
	if err != nil || msg.Topic != "t" || string(msg.Payload) != "xy" || !msg.Retained || id != 0 || qos != 0 {
		t.Fatalf("%+v id %d qos %d err %v", msg, id, qos, err)
	}
	if msg, _, _, err := parsePublish(0, []byte{0, 1, 't'}); err != nil || len(msg.Payload) != 0 || msg.Retained {
		t.Fatalf("an empty payload that is not retained: %+v err %v", msg, err)
	}
}

func TestParsePublishAtQoSOneHasAPacketIdentifier(t *testing.T) {
	msg, id, qos, err := parsePublish(0x02, []byte{0, 1, 't', 0x12, 0x34, 'p'})
	if err != nil || msg.Topic != "t" || string(msg.Payload) != "p" || id != 0x1234 || qos != 1 {
		t.Fatalf("%+v id %#x qos %d err %v", msg, id, qos, err)
	}
}

func TestParsePublishRefusesWhatIsShortOrOfAQualityThatDoesNotExist(t *testing.T) {
	for name, c := range map[string]struct {
		flags byte
		body  []byte
	}{
		"an empty body":            {0, nil},
		"a body of one byte":       {0, []byte{0}},
		"a topic longer than body": {0, []byte{0, 9, 't'}},
		"qos 1 without its id":     {0x02, []byte{0, 1, 't', 0x12}},
		"qos 2 without its id":     {0x04, []byte{0, 1, 't'}},
		"qos 3":                    {0x06, []byte{0, 1, 't', 0, 1}},
		"qos 1 and no id at all":   {0x02, []byte{0, 1, 't'}},
		"a topic length of 65535":  {0, []byte{0xff, 0xff, 't'}},
	} {
		if _, _, _, err := parsePublish(c.flags, c.body); err == nil {
			t.Fatalf("%s: expected an error", name)
		}
	}
}
