package main

import (
	"encoding/hex"
	"strings"
	"testing"
	"time"

	g "xabbo.b7c.io/goearth"
	gencoding "xabbo.b7c.io/goearth/encoding"
)

func encodeVL64(v int) []byte {
	buf := make([]byte, gencoding.VL64EncodeLen(v))
	gencoding.VL64Encode(buf, v)
	return buf
}

func encodeB64String(s string) []byte {
	buf := make([]byte, 2+len(s))
	gencoding.B64Encode(buf[:2], len(s))
	copy(buf[2:], s)
	return buf
}

func TestCatalogResolvesUnknownOriginsPackets(t *testing.T) {
	app := NewApp(nil)
	// Header 3217 is handle_chat_typing in scripts.bin
	app.capturePacket(g.In, 1, 3217, "?", []byte{}, time.Now())

	pkts := app.GetPackets(0)
	if len(pkts) != 1 {
		t.Fatalf("got %d packets, want 1", len(pkts))
	}
	if pkts[0].Name != "CHAT_TYPING" {
		t.Fatalf("resolved name = %q, want CHAT_TYPING", pkts[0].Name)
	}

	details, err := app.GetPacketDetails(pkts[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if details.Decoded.Handler != "handle_chat_typing" {
		t.Fatalf("handler = %q, want handle_chat_typing", details.Decoded.Handler)
	}
}

func TestDecodeIncomingChatExact(t *testing.T) {
	app := NewApp(nil)
	payload := append(encodeVL64(12), []byte("hello world\x02")...)
	app.capturePacket(g.In, 2, 24, "CHAT", payload, time.Now())

	details, err := app.GetPacketDetails(1)
	if err != nil {
		t.Fatal(err)
	}
	if details.Decoded.Mode != "exact" {
		t.Fatalf("mode = %q, want exact", details.Decoded.Mode)
	}
	if !strings.Contains(details.Decoded.Text, "User Index:") || !strings.Contains(details.Decoded.Text, "12") {
		t.Fatalf("missing user index in decoded text:\n%s", details.Decoded.Text)
	}
	if !strings.Contains(details.Decoded.Text, "hello world") {
		t.Fatalf("missing message in decoded text:\n%s", details.Decoded.Text)
	}
}

func TestDecodeOutgoingChatExact(t *testing.T) {
	app := NewApp(nil)
	payload := encodeB64String("gg everyone")
	app.capturePacket(g.Out, 3, 52, "?", payload, time.Now())

	details, err := app.GetPacketDetails(1)
	if err != nil {
		t.Fatal(err)
	}
	if details.Summary.Name != "CHAT" {
		t.Fatalf("summary name = %q, want CHAT", details.Summary.Name)
	}
	if details.Decoded.Mode != "exact" || !strings.Contains(details.Decoded.Text, "gg everyone") {
		t.Fatalf("unexpected decoded output:\n%s", details.Decoded.Text)
	}
}

func TestDecodeByClientSchemaFromScriptsBin(t *testing.T) {
	app := NewApp(nil)
	// Header 129 = handle_presentopen, reads = ["string", "string", "string"]
	payload := []byte("rare_dragon\x02dragon lamp\x02Happy Birthday!\x02")
	app.capturePacket(g.In, 4, 129, "?", payload, time.Now())

	details, err := app.GetPacketDetails(1)
	if err != nil {
		t.Fatal(err)
	}
	if details.Decoded.Mode != "client-schema" {
		t.Fatalf("mode = %q, want client-schema", details.Decoded.Mode)
	}
	if len(details.Decoded.Fields) != 3 {
		t.Fatalf("got %d fields, want 3: %+v", len(details.Decoded.Fields), details.Decoded.Fields)
	}
	if details.Decoded.Fields[2].Value != "Happy Birthday!" {
		t.Fatalf("field 3 = %q, want Happy Birthday!", details.Decoded.Fields[2].Value)
	}
}

func TestDecodeUsers28Exact(t *testing.T) {
	app := NewApp(nil)
	payload := []byte("i:0\ra:42\rn:Dubbo\rf:hd-180-1\rs:M\rl:3 4 0.0\rc:hello\r")
	app.capturePacket(g.In, 5, 28, "USERS", payload, time.Now())

	details, err := app.GetPacketDetails(1)
	if err != nil {
		t.Fatal(err)
	}
	if details.Decoded.Mode != "exact" {
		t.Fatalf("mode = %q, want exact", details.Decoded.Mode)
	}
	if !strings.Contains(details.Decoded.Text, "Username:") || !strings.Contains(details.Decoded.Text, "Dubbo") {
		t.Fatalf("expected username in decoded text:\n%s", details.Decoded.Text)
	}
}

func TestDecodeUsers28KeystoneBinary(t *testing.T) {
	app := NewApp(nil)
	// Real captured Korupt + Habbohagen Keystone USERS(28) payload (without 2-byte header)
	payload, err := hex.DecodeString("4a5041634173444b6f727570740268722d3137302d313036312e68642d3138302d313031342e63682d3233352d313236372e6c672d3237302d313331342e73682d3330302d313331342e68612d313031332d313236372e68652d313630312d312e66612d313230342d312e63612d313831302d31026d02546865204b696e67206f662044656e6d61726b20c2bb204d7c0250455344302e3002025832360249737464026372722e36320250414853464977656c636f6d655f63726577025b636f6c6f723d233333393930305d57656c636f6d6520437265775b2f636f6c6f725d024920025241625e654a486162626f686167656e0268722d3137302d313036312e68642d3138302d313031342e63682d3830392d313331302e6c672d3237302d313233392e73682d3330302d313231342e68612d313031312d313232302e66612d313230342d31026d02c2bb20466f756e646564206279204b6f7275707420c2bb0250455142302e3002024f424430310249737464026372722e3602504148535648484a504148524148")
	if err != nil {
		t.Fatal(err)
	}
	app.capturePacket(g.In, 6, 28, "USERS", payload, time.Now())

	details, err := app.GetPacketDetails(1)
	if err != nil {
		t.Fatal(err)
	}
	if details.Decoded.Mode != "exact" {
		t.Fatalf("mode = %q, want exact", details.Decoded.Mode)
	}
	for _, want := range []string{`name="Korupt"`, "chatID=4", "tradeID=78599", "welcome_crew", `name="Habbohagen"`, "chatID=6", "Client Surfaces:"} {
		if !strings.Contains(details.Decoded.Text, want) {
			t.Fatalf("missing %q in decoded text:\n%s", want, details.Decoded.Text)
		}
	}
}

func TestOfficialFurniNamesFromExternalTexts(t *testing.T) {
	cases := map[string]string{
		"rare_dragonlamp*0":    "Fire Dragon Lamp",
		"rare_dragonlamp*2":    "Jade Dragon Lamp",
		"edice":                "Holo-dice",
		"edicehc":              "Dicemaster",
		"table_plasto_4leg*14": "HC table",
	}
	for cls, want := range cases {
		if got := formatFurniClassName(cls); got != want {
			t.Errorf("formatFurniClassName(%q) = %q, want %q", cls, got, want)
		}
	}
}
