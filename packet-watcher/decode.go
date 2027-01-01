package main

import (
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"unicode"

	gencoding "xabbo.b7c.io/goearth/encoding"
)

//go:embed protocol_catalog.json
var protocolCatalogJSON []byte

//go:embed furni_names.json
var furniNamesJSON []byte

type catalogAlias struct {
	Name    string   `json:"name"`
	Handler string   `json:"handler,omitempty"`
	Scripts []string `json:"scripts,omitempty"`
}

type incomingCatalogEntry struct {
	Header  int            `json:"header"`
	Name    string         `json:"name"`
	Handler string         `json:"handler"`
	Scripts []string       `json:"scripts"`
	Summary string         `json:"summary"`
	Reads   []string       `json:"reads"`
	Aliases []catalogAlias `json:"aliases,omitempty"`
}

type outgoingCatalogEntry struct {
	Header  int            `json:"header"`
	Headers []int          `json:"headers,omitempty"`
	Name    string         `json:"name"`
	Scripts []string       `json:"scripts"`
	Summary string         `json:"summary"`
	Aliases []catalogAlias `json:"aliases,omitempty"`
}

type protocolCatalog struct {
	Source           string                          `json:"source"`
	IncomingByHeader map[string]incomingCatalogEntry `json:"incomingByHeader"`
	OutgoingByHeader map[string]outgoingCatalogEntry `json:"outgoingByHeader"`
	OutgoingByName   map[string]outgoingCatalogEntry `json:"outgoingByName"`
}

// DecodedField represents one decoded field or token from a packet payload.
type DecodedField struct {
	Label string `json:"label"`
	Type  string `json:"type"`
	Value string `json:"value"`
}

// PacketDecoded holds the human-readable interpretation and field breakdown of a packet.
type PacketDecoded struct {
	ResolvedName string         `json:"resolvedName"`
	Aliases      []string       `json:"aliases,omitempty"`
	Purpose      string         `json:"purpose"`
	Handler      string         `json:"handler"`
	Script       string         `json:"script"`
	Mode         string         `json:"mode"`
	Summary      string         `json:"summary"`
	Fields       []DecodedField `json:"fields"`
	Text         string         `json:"text"`
}

var (
	catalogOnce    sync.Once
	catalogData    protocolCatalog
	furniNamesOnce sync.Once
	furniNamesMap  map[string]string
)

func getFurniNames() map[string]string {
	furniNamesOnce.Do(func() {
		furniNamesMap = make(map[string]string)
		_ = json.Unmarshal(furniNamesJSON, &furniNamesMap)
	})
	return furniNamesMap
}

func getCatalog() *protocolCatalog {
	catalogOnce.Do(func() {
		_ = json.Unmarshal(protocolCatalogJSON, &catalogData)
	})
	return &catalogData
}

// resolvePacketName fills in unknown G-Earth packet names using the unpacked Origins catalog.
func resolvePacketName(direction string, header uint16, gearthName string) string {
	trimmed := strings.TrimSpace(gearthName)
	if trimmed != "" && trimmed != "?" && !strings.EqualFold(trimmed, "unknown") {
		return trimmed
	}
	cat := getCatalog()
	key := strconv.Itoa(int(header))
	switch strings.ToLower(direction) {
	case "in":
		if e, ok := cat.IncomingByHeader[key]; ok && e.Name != "" {
			return e.Name
		}
	case "out":
		if e, ok := cat.OutgoingByHeader[key]; ok && e.Name != "" {
			return e.Name
		}
	}
	if trimmed == "" {
		return "?"
	}
	return trimmed
}

var friendlyPurposeIn = map[uint16]string{
	1:   "Server sends Diffie-Hellman / RC4 secret key for session encryption.",
	2:   "Server grants user rights / FUSE permissions.",
	5:   "Server sends logged-in user's profile details (ID, name, figure, sex, motto).",
	6:   "Server sends credit balance (purse).",
	7:   "Server sends Habbo Club subscription info.",
	11:  "Server sends core currency balances.",
	12:  "Server sends initial friend list.",
	13:  "Server sends friend list update (online status, room, requests).",
	24:  "A user spoke in the room (normal chat).",
	25:  "A user whispered to you in the room.",
	26:  "A user shouted in the room.",
	28:  "Server lists avatars/users currently in or entering the room.",
	29:  "A user left the room.",
	30:  "Server sends room heightmap / floor layout.",
	31:  "Server sends room model and floorplan info.",
	32:  "Server sends all floor furniture objects in the room.",
	33:  "Server confirms room entry / room ready.",
	34:  "Server sends avatar movement, position, rotation, and action status updates.",
	45:  "Server sends all wall items in the room.",
	48:  "A wall item was added to the room.",
	54:  "Server sends room details (name, owner, description, capacity, trading).",
	83:  "A wall item was removed from the room.",
	85:  "A wall item in the room was updated.",
	88:  "A floor furniture item's state/stuffdata changed.",
	90:  "Server sends a dice roll result.",
	93:  "A floor furniture object was placed in the room.",
	94:  "A floor furniture object was picked up / removed from the room.",
	95:  "A floor furniture object was moved or rotated.",
	98:  "Server sends inventory / hand strip items.",
	104: "A trade window was opened.",
	108: "Server sends current trade offers (both players' items and accept states).",
	109: "A player accepted or unaccepted the trade.",
	110: "The trade was closed / cancelled.",
	112: "The trade completed successfully.",
	129: "A gift / present was opened.",
	134: "Incoming console / messenger chat message from a friend.",
	139: "Server-wide broadcast / hotel alert message.",
	140: "Server sends inventory strip page info.",
}

var friendlyPurposeOut = map[uint16]string{
	4:  "Client attempts to log in.",
	5:  "Client sends client version check.",
	6:  "Client sends machine unique ID.",
	7:  "Client requests logged-in user's profile info.",
	8:  "Client requests credit balance.",
	12: "Client initializes the friend list.",
	52: "Client sends a normal chat message in the room.",
	55: "Client sends a shout message in the room.",
	56: "Client sends a whisper message to another user.",
	68: "Client unaccepts the current trade.",
	69: "Client accepts the current trade.",
	70: "Client closes / cancels the current trade.",
	71: "Client opens a trade with another user.",
	72: "Client adds an item from inventory to the trade.",
	73: "Client moves or rotates a floor furniture item.",
	74: "Client updates a furniture item's state (toggle/use).",
	75: "Client walks to target room tile coordinates (X, Y).",
	76: "Client rolls a dice.",
	77: "Client turns off / closes a dice.",
	90: "Client places a furniture item into the room.",
	94: "Client waves.",
	99: "Client picks up a furniture item into inventory.",
}

// decodePacket decodes a captured packet using known schemas, extracted scripts.bin schemas,
// and a Shockwave wire-format fallback so the user sees full human-readable content.
func decodePacket(summary PacketSummary, payload []byte) PacketDecoded {
	cat := getCatalog()
	dir := strings.ToLower(summary.Direction)
	key := strconv.Itoa(int(summary.Header))

	dec := PacketDecoded{
		ResolvedName: resolvePacketName(dir, summary.Header, summary.Name),
	}

	var catalogReads []string
	if dir == "in" {
		if e, ok := cat.IncomingByHeader[key]; ok {
			dec.Handler = e.Handler
			if len(e.Scripts) > 0 {
				dec.Script = strings.Join(e.Scripts, ", ")
			}
			for _, a := range e.Aliases {
				label := a.Name
				if a.Handler != "" && !strings.EqualFold(a.Handler, a.Name) {
					label = fmt.Sprintf("%s (%s)", a.Name, a.Handler)
				}
				dec.Aliases = append(dec.Aliases, label)
			}
			dec.Purpose = fmt.Sprintf("Server → Client: %s.", e.Summary)
			catalogReads = e.Reads
		}
		if p, ok := friendlyPurposeIn[summary.Header]; ok {
			dec.Purpose = p
		}
	} else if dir == "out" {
		if e, ok := cat.OutgoingByHeader[key]; ok {
			if len(e.Scripts) > 0 {
				dec.Script = strings.Join(e.Scripts, ", ")
			}
			for _, a := range e.Aliases {
				dec.Aliases = append(dec.Aliases, a.Name)
			}
			dec.Purpose = fmt.Sprintf("Client → Server: %s.", e.Summary)
		} else if e, ok := cat.OutgoingByName[strings.ToUpper(dec.ResolvedName)]; ok {
			if len(e.Scripts) > 0 {
				dec.Script = strings.Join(e.Scripts, ", ")
			}
			dec.Purpose = fmt.Sprintf("Client → Server: %s.", e.Summary)
		}
		if p, ok := friendlyPurposeOut[summary.Header]; ok {
			dec.Purpose = p
		}
	}

	if dec.Purpose == "" {
		if dir == "in" {
			dec.Purpose = "Server → Client packet (no catalog description found)."
		} else if dir == "out" {
			dec.Purpose = "Client → Server packet (no catalog description found)."
		} else {
			dec.Purpose = "Captured packet."
		}
	}

	if len(payload) == 0 {
		dec.Mode = "empty"
		dec.Summary = "(empty payload — header only, no body bytes)"
		dec.Text = formatDecodedText(dec)
		return dec
	}

	// Tier 1: Exact hand-crafted decoders for common Habbo Origins packets.
	if fields, summaryText, ok := decodeKnownPacket(dir, summary.Header, payload); ok {
		dec.Mode = "exact"
		dec.Summary = summaryText
		dec.Fields = fields
		dec.Text = formatDecodedText(dec)
		return dec
	}

	// Tier 2: Schema extracted from unpacked scripts.bin handler bytecode.
	if dir == "in" && len(catalogReads) > 0 {
		if fields, ok := decodeByReadsSchema(payload, catalogReads); ok {
			dec.Mode = "client-schema"
			dec.Summary = fmt.Sprintf("Decoded %d field(s) using client handler schema (%s)", len(fields), dec.Handler)
			dec.Fields = fields
			dec.Text = formatDecodedText(dec)
			return dec
		}
	}

	// Tier 3: Generic Shockwave wire-format tokenizer (structured text, 0x02 strings, VL64, B64).
	fields, mode, summaryText := decodeGenericShockwave(dir, payload)
	dec.Mode = mode
	dec.Summary = summaryText
	dec.Fields = fields
	dec.Text = formatDecodedText(dec)
	return dec
}

func formatDecodedText(dec PacketDecoded) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Packet:  %s\n", dec.ResolvedName)
	if len(dec.Aliases) > 0 {
		fmt.Fprintf(&b, "Aliases: %s\n", strings.Join(dec.Aliases, ", "))
	}
	fmt.Fprintf(&b, "Purpose: %s\n", dec.Purpose)
	if dec.Handler != "" || dec.Script != "" {
		loc := dec.Script
		if dec.Handler != "" {
			if loc != "" {
				loc += " → " + dec.Handler
			} else {
				loc = dec.Handler
			}
		}
		fmt.Fprintf(&b, "Client:  %s\n", loc)
	}
	if dec.Mode != "" {
		fmt.Fprintf(&b, "Decode:  %s", dec.Mode)
		if dec.Summary != "" {
			fmt.Fprintf(&b, " — %s", dec.Summary)
		}
		b.WriteByte('\n')
	}
	if len(dec.Fields) > 0 {
		b.WriteByte('\n')
		for _, f := range dec.Fields {
			if f.Type != "" {
				fmt.Fprintf(&b, "%-20s [%s] %s\n", f.Label+":", f.Type, f.Value)
			} else {
				fmt.Fprintf(&b, "%-20s %s\n", f.Label+":", f.Value)
			}
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// --- Shockwave low-level readers ---

func readVL64(data []byte, pos int) (int, int, bool) {
	if pos >= len(data) {
		return 0, pos, false
	}
	b0 := data[pos]
	if b0 < 0x40 || b0 > 0x7f {
		return 0, pos, false
	}
	n := gencoding.VL64DecodeLen(b0)
	if n < 1 || n > 6 || pos+n > len(data) {
		return 0, pos, false
	}
	for i := 1; i < n; i++ {
		if data[pos+i] < 0x40 || data[pos+i] > 0x7f {
			return 0, pos, false
		}
	}
	return gencoding.VL64Decode(data[pos : pos+n]), pos + n, true
}

func readB64(data []byte, pos int, width int) (int, int, bool) {
	if width <= 0 || pos+width > len(data) {
		return 0, pos, false
	}
	for i := 0; i < width; i++ {
		if data[pos+i] < 0x40 || data[pos+i] > 0x7f {
			return 0, pos, false
		}
	}
	return gencoding.B64Decode(data[pos : pos+width]), pos + width, true
}

func readShockwaveInString(data []byte, pos int) (string, int, bool) {
	if pos > len(data) {
		return "", pos, false
	}
	idx := -1
	for i := pos; i < len(data); i++ {
		if data[i] == 0x02 {
			idx = i
			break
		}
	}
	if idx == -1 {
		return "", pos, false
	}
	return strings.ToValidUTF8(string(data[pos:idx]), ""), idx + 1, true
}

func readShockwaveOutString(data []byte, pos int) (string, int, bool) {
	slen, next, ok := readB64(data, pos, 2)
	if !ok || slen < 0 || next+slen > len(data) {
		return "", pos, false
	}
	return strings.ToValidUTF8(string(data[next : next+slen]), ""), next + slen, true
}

// --- Tier 1: Exact decoders for common Habbo Origins packets ---

func decodeKnownPacket(dir string, header uint16, payload []byte) ([]DecodedField, string, bool) {
	if dir == "in" {
		switch header {
		case 24, 25, 26: // CHAT, WHISPER, SHOUT
			userIdx, pos, ok := readVL64(payload, 0)
			if !ok {
				return nil, "", false
			}
			msg, pos2, ok := readShockwaveInString(payload, pos)
			if !ok {
				msg = strings.ToValidUTF8(string(payload[pos:]), "")
				pos2 = len(payload)
			}
			kind := map[uint16]string{24: "Chat", 25: "Whisper", 26: "Shout"}[header]
			fields := []DecodedField{
				{Label: "User Index", Type: "vl64", Value: strconv.Itoa(userIdx)},
				{Label: "Message", Type: "string", Value: msg},
			}
			appendRemainder(&fields, payload, pos2)
			return fields, fmt.Sprintf("%s from user #%d: %q", kind, userIdx, msg), true

		case 28: // USERS
			return decodeUsers28(payload)

		case 29: // LOGOUT (user left room)
			text := strings.TrimSpace(strings.ToValidUTF8(string(payload), ""))
			return []DecodedField{{Label: "User Index", Type: "text", Value: text}}, fmt.Sprintf("User #%s left room", text), true

		case 34: // STATUS (avatar movement/actions)
			return decodeStatus34(payload)

		case 45: // ITEMS (wall items)
			return decodeWallItems(payload)

		case 88: // STUFFDATAUPDATE
			return decodeStuffDataUpdate(payload)

		case 90: // DICE_VALUE
			return decodeDiceValue(payload)

		case 104: // TRADE_OPEN
			return decodeTradeOpen104(payload)

		case 108: // TRADE_ITEMS
			return decodeTradeItems(payload)

		case 109: // TRADE_ACCEPT
			return decodeTradeAccept109(payload)

		case 6: // PURSE
			text := strings.TrimSpace(strings.TrimSuffix(strings.ToValidUTF8(string(payload), ""), "\x02"))
			return []DecodedField{{Label: "Credits", Type: "text", Value: text}}, fmt.Sprintf("Credits balance: %s", text), true

		case 139: // SYSTEMBROADCAST / hotel alert
			msg := strings.TrimSuffix(strings.ToValidUTF8(string(payload), ""), "\x02")
			return []DecodedField{{Label: "Alert Message", Type: "string", Value: msg}}, "Hotel broadcast message", true
		}
	}

	if dir == "out" {
		switch header {
		case 52, 55, 56: // CHAT, SHOUT, WHISPER
			msg, pos, ok := readShockwaveOutString(payload, 0)
			if !ok {
				return nil, "", false
			}
			kind := map[uint16]string{52: "Chat", 55: "Shout", 56: "Whisper"}[header]
			fields := []DecodedField{}
			if header == 56 {
				parts := strings.SplitN(msg, " ", 2)
				if len(parts) == 2 {
					fields = append(fields,
						DecodedField{Label: "Target User", Type: "string", Value: parts[0]},
						DecodedField{Label: "Message", Type: "string", Value: parts[1]},
					)
				} else {
					fields = append(fields, DecodedField{Label: "Message", Type: "string", Value: msg})
				}
			} else {
				fields = append(fields, DecodedField{Label: "Message", Type: "string", Value: msg})
			}
			appendRemainder(&fields, payload, pos)
			return fields, fmt.Sprintf("%s: %q", kind, msg), true

		case 75: // MOVE (2x 2-byte B64 coordinates)
			if len(payload) == 4 {
				x, p1, ok1 := readB64(payload, 0, 2)
				y, _, ok2 := readB64(payload, p1, 2)
				if ok1 && ok2 {
					return []DecodedField{
						{Label: "Target X", Type: "b64", Value: strconv.Itoa(x)},
						{Label: "Target Y", Type: "b64", Value: strconv.Itoa(y)},
					}, fmt.Sprintf("Walk to tile (%d, %d)", x, y), true
				}
			}

		case 76, 77: // THROW_DICE, DICE_OFF
			text := strings.TrimSpace(strings.ToValidUTF8(string(payload), ""))
			action := "Roll dice"
			if header == 77 {
				action = "Turn off dice"
			}
			return []DecodedField{{Label: "Dice ID", Type: "text", Value: text}}, fmt.Sprintf("%s #%s", action, text), true
		}
	}

	return nil, "", false
}

func decodeUsers28(payload []byte) ([]DecodedField, string, bool) {
	if fields, summary, ok := decodeUsers28Keystone(payload); ok {
		return fields, summary, true
	}

	raw := strings.ToValidUTF8(string(payload), "")
	lines := strings.Split(raw, "\r")
	keyLabels := map[string]string{
		"i": "User Index",
		"a": "Account ID",
		"n": "Username",
		"f": "Figure",
		"s": "Sex",
		"l": "Position (x y z)",
		"c": "Motto",
		"b": "Badge",
		"p": "Pool Figure",
	}
	var fields []DecodedField
	userNum := 0
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "i:") {
			userNum++
		}
		if idx := strings.IndexByte(line, ':'); idx > 0 && idx <= 4 {
			k := line[:idx]
			v := line[idx+1:]
			label := keyLabels[k]
			if label == "" {
				label = "Field " + k
			}
			if userNum > 0 {
				label = fmt.Sprintf("User %d %s", userNum, label)
			}
			fields = append(fields, DecodedField{Label: label, Type: "kv", Value: v})
		} else {
			fields = append(fields, DecodedField{Label: "Line", Type: "text", Value: line})
		}
	}
	if len(fields) == 0 {
		return nil, "", false
	}
	summary := fmt.Sprintf("%d user record(s) in room", maxInt(userNum, 1))
	return fields, summary, true
}

func decodeUsers28Keystone(payload []byte) ([]DecodedField, string, bool) {
	data := payload
	if len(data) >= 2 && data[0] == '@' && data[1] == '\\' {
		data = data[2:]
	}
	count, pos, ok := readVL64(data, 0)
	if !ok || count < 0 || count > 500 {
		return nil, "", false
	}
	if count == 0 {
		return []DecodedField{{Label: "Entity Count", Type: "vl64", Value: "0"}}, "0 entities in room", true
	}

	var fields []DecodedField
	fields = append(fields, DecodedField{Label: "Entity Count", Type: "vl64", Value: strconv.Itoa(count)})

	humans, pets, bots := 0, 0, 0
	for i := 0; i < count; i++ {
		chatID, p1, ok := readVL64(data, pos)
		if !ok {
			return nil, "", false
		}
		tradeID, p2, ok := readVL64(data, p1)
		if !ok {
			return nil, "", false
		}
		name, p3, ok := readShockwaveInString(data, p2)
		if !ok {
			return nil, "", false
		}
		figure, p4, ok := readShockwaveInString(data, p3)
		if !ok {
			return nil, "", false
		}
		sex, p5, ok := readShockwaveInString(data, p4)
		if !ok {
			return nil, "", false
		}
		motto, p6, ok := readShockwaveInString(data, p5)
		if !ok {
			return nil, "", false
		}
		x, p7, ok := readVL64(data, p6)
		if !ok {
			return nil, "", false
		}
		y, p8, ok := readVL64(data, p7)
		if !ok {
			return nil, "", false
		}
		z, p9, ok := readShockwaveInString(data, p8)
		if !ok {
			return nil, "", false
		}
		_, p10, ok := readShockwaveInString(data, p9) // poolFigure
		if !ok {
			return nil, "", false
		}
		badge, p11, ok := readShockwaveInString(data, p10)
		if !ok {
			return nil, "", false
		}
		entityType, p12, ok := readVL64(data, p11)
		if !ok {
			return nil, "", false
		}
		pos = p12

		kind := "user"
		titleSummary := ""
		switch entityType {
		case 1:
			humans++
			if _, pos, ok = readShockwaveInString(data, pos); !ok { // expression
				return nil, "", false
			}
			if _, pos, ok = readShockwaveInString(data, pos); !ok { // action
				return nil, "", false
			}
			if _, pos, ok = readVL64(data, pos); !ok { // direction
				return nil, "", false
			}
			if _, pos, ok = readVL64(data, pos); !ok { // furni
				return nil, "", false
			}
			if _, pos, ok = readVL64(data, pos); !ok { // plate
				return nil, "", false
			}
			var hasTitle int
			if hasTitle, pos, ok = readVL64(data, pos); !ok {
				return nil, "", false
			}
			if hasTitle != 0 {
				var tCode, tDisp string
				if tCode, pos, ok = readShockwaveInString(data, pos); !ok {
					return nil, "", false
				}
				if tDisp, pos, ok = readShockwaveInString(data, pos); !ok {
					return nil, "", false
				}
				if _, pos, ok = readVL64(data, pos); !ok { // isPrefix
					return nil, "", false
				}
				if _, pos, ok = readShockwaveInString(data, pos); !ok { // joinText
					return nil, "", false
				}
				titleSummary = fmt.Sprintf(" title=%s(%s)", tCode, tDisp)
			}
		case 2:
			pets++
			kind = "pet"
		case 3, 4:
			bots++
			kind = "bot"
			if _, pos, ok = readVL64(data, pos); !ok { // interactionID
				return nil, "", false
			}
		default:
			humans++
		}

		desc := fmt.Sprintf("name=%q chatID=%d tradeID=%d sex=%s pos=(%d,%d,%s)", name, chatID, tradeID, sex, x, y, z)
		if badge != "" {
			desc += fmt.Sprintf(" badge=%s", badge)
		}
		if motto != "" {
			desc += fmt.Sprintf(" motto=%q", motto)
		}
		if titleSummary != "" {
			desc += titleSummary
		}
		if figure != "" && len(figure) <= 64 {
			desc += fmt.Sprintf(" fig=%s", figure)
		}
		fields = append(fields, DecodedField{
			Label: fmt.Sprintf("Entity %d", i+1),
			Type:  kind,
			Value: desc,
		})
	}

	// Optional trailing petLinks and clientSurfaces
	if pos < len(data) {
		if plCount, pNext, ok := readVL64(data, pos); ok && plCount >= 0 && plCount <= 500 {
			p := pNext
			okAll := true
			for i := 0; i < plCount; i++ {
				if _, p, ok = readVL64(data, p); !ok {
					okAll = false
					break
				}
				if _, p, ok = readVL64(data, p); !ok {
					okAll = false
					break
				}
			}
			if okAll {
				pos = p
				if plCount > 0 {
					fields = append(fields, DecodedField{Label: "Pet Links", Type: "vl64", Value: strconv.Itoa(plCount)})
				}
			}
		}
	}
	if pos < len(data) {
		if csCount, pNext, ok := readVL64(data, pos); ok && csCount >= 0 && csCount <= 500 {
			p := pNext
			okAll := true
			for i := 0; i < csCount; i++ {
				if _, p, ok = readVL64(data, p); !ok {
					okAll = false
					break
				}
				if _, p, ok = readVL64(data, p); !ok {
					okAll = false
					break
				}
			}
			if okAll {
				pos = p
				fields = append(fields, DecodedField{Label: "Client Surfaces", Type: "vl64", Value: strconv.Itoa(csCount)})
			}
		}
	}
	appendRemainder(&fields, data, pos)

	summary := fmt.Sprintf("%d entity(s) in room (%d user, %d pet, %d bot)", count, humans, pets, bots)
	return fields, summary, true
}

func decodeStatus34(payload []byte) ([]DecodedField, string, bool) {
	raw := strings.ToValidUTF8(string(payload), "")
	lines := strings.Split(raw, "\r")
	var fields []DecodedField
	count := 0
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		count++
		parts := strings.SplitN(line, " ", 3)
		if len(parts) >= 2 {
			userIdx := parts[0]
			coords := strings.Split(parts[1], ",")
			desc := parts[1]
			if len(coords) >= 5 {
				desc = fmt.Sprintf("pos=(%s,%s,%s) headDir=%s bodyDir=%s", coords[0], coords[1], coords[2], coords[3], coords[4])
			}
			if len(parts) == 3 && parts[2] != "" {
				desc += " actions=" + parts[2]
			}
			fields = append(fields, DecodedField{
				Label: fmt.Sprintf("User #%s", userIdx),
				Type:  "status",
				Value: desc,
			})
		} else {
			fields = append(fields, DecodedField{Label: fmt.Sprintf("Entry %d", count), Type: "text", Value: line})
		}
	}
	if count == 0 {
		return nil, "", false
	}
	return fields, fmt.Sprintf("%d avatar status update(s)", count), true
}

func decodeWallItems(payload []byte) ([]DecodedField, string, bool) {
	raw := strings.ToValidUTF8(string(payload), "")
	lines := strings.Split(raw, "\r")
	var fields []DecodedField
	count := 0
	for _, line := range lines {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\x02"))
		if line == "" {
			continue
		}
		count++
		cols := strings.Split(line, "\t")
		if len(cols) >= 5 {
			fields = append(fields, DecodedField{
				Label: fmt.Sprintf("Wall Item %d", count),
				Type:  "item",
				Value: fmt.Sprintf("id=%s class=%s owner=%s loc=%s data=%s", cols[0], cols[1], cols[2], cols[3], cols[4]),
			})
		} else {
			fields = append(fields, DecodedField{Label: fmt.Sprintf("Wall Item %d", count), Type: "text", Value: line})
		}
	}
	if count == 0 {
		return nil, "", false
	}
	return fields, fmt.Sprintf("%d wall item(s)", count), true
}

func decodeStuffDataUpdate(payload []byte) ([]DecodedField, string, bool) {
	idStr, p1, ok := readShockwaveInString(payload, 0)
	if !ok {
		return nil, "", false
	}
	stateStr, p2, ok2 := readShockwaveInString(payload, p1)
	if !ok2 {
		stateStr = strings.ToValidUTF8(string(payload[p1:]), "")
		p2 = len(payload)
	}
	fields := []DecodedField{
		{Label: "Furni ID", Type: "string", Value: idStr},
		{Label: "New State", Type: "string", Value: stateStr},
	}
	appendRemainder(&fields, payload, p2)
	return fields, fmt.Sprintf("Furni #%s state → %q", idStr, stateStr), true
}

func decodeDiceValue(payload []byte) ([]DecodedField, string, bool) {
	// Shockwave Origins DICE_VALUE can be ASCII ("<id> <encoded>" or "<id>\x02...") or VL64.
	raw := strings.TrimSpace(strings.TrimSuffix(strings.ToValidUTF8(string(payload), ""), "\x02"))
	parts := strings.Fields(raw)
	if len(parts) == 2 {
		diceID, err1 := strconv.Atoi(parts[0])
		rawVal, err2 := strconv.Atoi(parts[1])
		if err1 == nil && err2 == nil {
			face := rawVal - diceID*38
			fields := []DecodedField{
				{Label: "Dice ID", Type: "int", Value: strconv.Itoa(diceID)},
				{Label: "Raw Value", Type: "int", Value: strconv.Itoa(rawVal)},
			}
			summary := fmt.Sprintf("Dice #%d", diceID)
			if face >= 0 && face <= 6 {
				fields = append(fields, DecodedField{Label: "Dice Face", Type: "int", Value: strconv.Itoa(face)})
				summary = fmt.Sprintf("Dice #%d rolled %d", diceID, face)
			}
			return fields, summary, true
		}
	}
	return nil, "", false
}

type parsedTradeItem struct {
	StripID     int
	StripType   string // "s" (floor) or "i" (wall)
	ItemID      int
	ClassID     int
	ClassName   string
	DisplayName string
	Colors      string
	DimX, DimY  int
	Category    string
	IsGroupable bool
	Restricted  bool
	Data        string
	Day         int
	Month       int
	Year        int
	SongID      int
}

type parsedTradeSide struct {
	UserID int
	Items  []parsedTradeItem
}

func formatFurniClassName(className string) string {
	clean := strings.TrimSpace(className)
	if clean == "" {
		return ""
	}
	names := getFurniNames()
	lower := strings.ToLower(clean)
	if official, ok := names[lower]; ok && official != "" {
		return official
	}
	base := clean
	if idx := strings.IndexByte(clean, '*'); idx != -1 {
		base = clean[:idx]
		suffix := clean[idx+1:]
		if official, ok := names[strings.ToLower(base)]; ok && official != "" {
			if suffix != "" && suffix != "0" {
				return fmt.Sprintf("%s (*%s)", official, suffix)
			}
			return official
		}
	}
	parts := strings.Split(base, "_")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}

func primaryFurniColor(colors string) string {
	for _, part := range strings.Split(colors, ",") {
		c := strings.TrimSpace(part)
		if !strings.HasPrefix(c, "#") || (len(c) != 7 && len(c) != 4) {
			continue
		}
		if !strings.EqualFold(c, "#ffffff") && !strings.EqualFold(c, "#fff") {
			return c
		}
	}
	for _, part := range strings.Split(colors, ",") {
		c := strings.TrimSpace(part)
		if strings.HasPrefix(c, "#") && (len(c) == 7 || len(c) == 4) {
			return c
		}
	}
	return ""
}

func decodeTradeOpen104(payload []byte) ([]DecodedField, string, bool) {
	u1, p1, ok1 := readVL64(payload, 0)
	c1, p2, ok2 := readVL64(payload, p1)
	u2, p3, ok3 := readVL64(payload, p2)
	c2, p4, ok4 := readVL64(payload, p3)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return nil, "", false
	}
	fields := []DecodedField{
		{Label: "Trader 1 ID", Type: "vl64", Value: strconv.Itoa(u1)},
		{Label: "Trader 1 Can Trade", Type: "bool", Value: strconv.FormatBool(c1 != 0)},
		{Label: "Trader 2 ID", Type: "vl64", Value: strconv.Itoa(u2)},
		{Label: "Trader 2 Can Trade", Type: "bool", Value: strconv.FormatBool(c2 != 0)},
	}
	appendRemainder(&fields, payload, p4)
	return fields, fmt.Sprintf("Trade opened between account #%d and #%d", u1, u2), true
}

func decodeTradeAccept109(payload []byte) ([]DecodedField, string, bool) {
	uid, p1, ok1 := readVL64(payload, 0)
	acc, p2, ok2 := readVL64(payload, p1)
	if !ok1 || !ok2 {
		return nil, "", false
	}
	accepted := acc != 0
	state := "unaccepted"
	if accepted {
		state = "accepted"
	}
	fields := []DecodedField{
		{Label: "Trader ID", Type: "vl64", Value: strconv.Itoa(uid)},
		{Label: "Accepted", Type: "bool", Value: strconv.FormatBool(accepted)},
	}
	appendRemainder(&fields, payload, p2)
	return fields, fmt.Sprintf("Account #%d %s trade", uid, state), true
}

// parseTradeItemsKeystone parses the exact Habbo Origins Keystone TRADE_ITEMS(108)
// binary layout verified from hh_room/Room Handler Class::handle_trade_items in scripts.bin.
func parseTradeItemsKeystone(payload []byte) ([]parsedTradeSide, int, int, bool) {
	pos := 0
	sides := make([]parsedTradeSide, 0, 2)
	for sideIdx := 0; sideIdx < 2; sideIdx++ {
		uid, p1, ok := readVL64(payload, pos)
		if !ok {
			return nil, 0, pos, false
		}
		itemCount, p2, ok := readVL64(payload, p1)
		if !ok || itemCount < 0 || itemCount > 500 {
			return nil, 0, pos, false
		}
		pos = p2
		items := make([]parsedTradeItem, 0, itemCount)
		for i := 0; i < itemCount; i++ {
			var it parsedTradeItem
			if it.StripID, pos, ok = readVL64(payload, pos); !ok {
				return nil, 0, pos, false
			}
			if it.StripType, pos, ok = readShockwaveInString(payload, pos); !ok {
				return nil, 0, pos, false
			}
			if it.ItemID, pos, ok = readVL64(payload, pos); !ok {
				return nil, 0, pos, false
			}
			if it.ClassID, pos, ok = readVL64(payload, pos); !ok {
				return nil, 0, pos, false
			}
			if it.ClassName, pos, ok = readShockwaveInString(payload, pos); !ok {
				return nil, 0, pos, false
			}
			it.DisplayName = formatFurniClassName(it.ClassName)

			isFloor := strings.EqualFold(it.StripType, "s")
			if isFloor {
				if it.Colors, pos, ok = readShockwaveInString(payload, pos); !ok {
					return nil, 0, pos, false
				}
				if it.DimX, pos, ok = readVL64(payload, pos); !ok {
					return nil, 0, pos, false
				}
				if it.DimY, pos, ok = readVL64(payload, pos); !ok {
					return nil, 0, pos, false
				}
			}
			if it.Category, pos, ok = readShockwaveInString(payload, pos); !ok {
				return nil, 0, pos, false
			}
			var grp, restr int
			if grp, pos, ok = readVL64(payload, pos); !ok {
				return nil, 0, pos, false
			}
			if restr, pos, ok = readVL64(payload, pos); !ok {
				return nil, 0, pos, false
			}
			it.IsGroupable = grp != 0
			it.Restricted = restr != 0
			if it.Data, pos, ok = readShockwaveInString(payload, pos); !ok {
				return nil, 0, pos, false
			}
			if it.Day, pos, ok = readVL64(payload, pos); !ok {
				return nil, 0, pos, false
			}
			if it.Month, pos, ok = readVL64(payload, pos); !ok {
				return nil, 0, pos, false
			}
			if it.Year, pos, ok = readVL64(payload, pos); !ok {
				return nil, 0, pos, false
			}
			if isFloor {
				if it.SongID, pos, ok = readVL64(payload, pos); !ok {
					return nil, 0, pos, false
				}
			}
			items = append(items, it)
		}
		sides = append(sides, parsedTradeSide{UserID: uid, Items: items})
	}

	rev := 0
	if pos < len(payload) {
		if r, pNext, ok := readVL64(payload, pos); ok {
			rev = r
			pos = pNext
		}
	}
	return sides, rev, pos, true
}

func decodeTradeItems(payload []byte) ([]DecodedField, string, bool) {
	if sides, rev, pos, ok := parseTradeItemsKeystone(payload); ok {
		var fields []DecodedField
		totalItems := 0
		for si, side := range sides {
			totalItems += len(side.Items)
			fields = append(fields, DecodedField{
				Label: fmt.Sprintf("Trader %d", si+1),
				Type:  "offer",
				Value: fmt.Sprintf("accountID=%d items=%d", side.UserID, len(side.Items)),
			})
			for ii, it := range side.Items {
				kind := "wall"
				if strings.EqualFold(it.StripType, "s") {
					kind = "floor"
				}
				val := fmt.Sprintf("%s [%s] (%s, id=%d, class=%s)", it.DisplayName, kind, it.Category, it.ItemID, it.ClassName)
				if it.Colors != "" {
					val += " colors=" + it.Colors
				}
				if it.Restricted {
					val += " [RESTRICTED]"
				}
				fields = append(fields, DecodedField{
					Label: fmt.Sprintf("Trader %d Item %d", si+1, ii+1),
					Type:  kind,
					Value: val,
				})
			}
		}
		if rev > 0 {
			fields = append(fields, DecodedField{Label: "Revision", Type: "vl64", Value: strconv.Itoa(rev)})
		}
		appendRemainder(&fields, payload, pos)
		return fields, fmt.Sprintf("Trade offers (%d total item(s), rev %d)", totalItems, rev), true
	}

	raw := strings.ToValidUTF8(string(payload), "")
	sections := strings.Split(raw, "\r\x02")
	if len(sections) == 1 {
		sections = strings.Split(raw, "\x02")
	}
	var fields []DecodedField
	for idx, sec := range sections {
		sec = strings.TrimSpace(sec)
		if sec == "" {
			continue
		}
		lines := strings.Split(sec, "\r")
		for li, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			cols := strings.Split(line, "\t")
			if li == 0 && len(cols) >= 2 {
				fields = append(fields, DecodedField{
					Label: fmt.Sprintf("Trader %d", idx+1),
					Type:  "offer",
					Value: fmt.Sprintf("name=%s accepted=%s", cols[0], cols[1]),
				})
			} else if len(cols) >= 5 {
				fields = append(fields, DecodedField{
					Label: fmt.Sprintf("Trader %d Item %d", idx+1, li),
					Type:  "item",
					Value: fmt.Sprintf("itemId=%s pos=%s type=%s id=%s class=%s", cols[0], cols[1], cols[2], cols[3], cols[4]),
				})
			} else {
				fields = append(fields, DecodedField{
					Label: fmt.Sprintf("Section %d.%d", idx+1, li+1),
					Type:  "text",
					Value: strings.Join(cols, " | "),
				})
			}
		}
	}
	if len(fields) == 0 {
		return nil, "", false
	}
	return fields, "Trade window offer snapshot", true
}

// --- Tier 2: Bytecode-extracted schema decoder ---

func decodeByReadsSchema(payload []byte, reads []string) ([]DecodedField, bool) {
	pos := 0
	var fields []DecodedField
	for i, kind := range reads {
		if pos >= len(payload) {
			break
		}
		switch kind {
		case "vl64_int":
			v, next, ok := readVL64(payload, pos)
			if !ok {
				return nil, false
			}
			fields = append(fields, DecodedField{
				Label: fmt.Sprintf("Field %d", i+1),
				Type:  "vl64",
				Value: strconv.Itoa(v),
			})
			pos = next
		case "string", "plain_string":
			s, next, ok := readShockwaveInString(payload, pos)
			if !ok {
				// Last string in packet might omit trailing 0x02
				if i == len(reads)-1 && isMostlyPrintable(payload[pos:]) {
					s = strings.ToValidUTF8(string(payload[pos:]), "")
					next = len(payload)
				} else {
					return nil, false
				}
			}
			fields = append(fields, DecodedField{
				Label: fmt.Sprintf("Field %d", i+1),
				Type:  "string",
				Value: s,
			})
			pos = next
		case "bool":
			v, next, ok := readVL64(payload, pos)
			if !ok {
				return nil, false
			}
			fields = append(fields, DecodedField{
				Label: fmt.Sprintf("Field %d", i+1),
				Type:  "bool",
				Value: strconv.FormatBool(v != 0),
			})
			pos = next
		default:
			return nil, false
		}
	}
	if len(fields) == 0 {
		return nil, false
	}
	// Accept schema decode if it consumed the entire payload or at least half of it cleanly.
	if pos < len(payload) {
		if pos*2 < len(payload) {
			return nil, false
		}
		appendRemainder(&fields, payload, pos)
	}
	return fields, true
}

// --- Tier 3: Generic Shockwave wire-format tokenizer ---

func decodeGenericShockwave(dir string, payload []byte) ([]DecodedField, string, string) {
	// 1. Outgoing B64-length-prefixed strings (very common for Client -> Server Shockwave)
	if dir == "out" {
		if fields, ok := tryDecodeOutgoingB64Stream(payload); ok {
			return fields, "shockwave-out", fmt.Sprintf("Decoded %d outgoing Shockwave field(s)", len(fields))
		}
	}

	// 2. Structured text (CR/LF/TAB records with printable ASCII/UTF-8)
	if isMostlyPrintable(payload) && (strings.ContainsAny(string(payload), "\r\n\t")) {
		fields := decodeStructuredText(payload)
		if len(fields) > 0 {
			return fields, "structured-text", fmt.Sprintf("Decoded %d text record(s)", len(fields))
		}
	}

	// 3. Incoming 0x02-delimited / VL64 mixed stream
	if containsByte(payload, 0x02) {
		fields := decodeMixedInStream(payload)
		if len(fields) > 0 {
			return fields, "shockwave-in", fmt.Sprintf("Decoded %d Shockwave token(s)", len(fields))
		}
	}

	// 4. Pure printable text
	if isMostlyPrintable(payload) {
		text := strings.ToValidUTF8(string(payload), "")
		return []DecodedField{{Label: "Text", Type: "string", Value: text}}, "text", "Plain text payload"
	}

	// 5. Try VL64 integer sequence
	if fields, ok := tryDecodeVL64Sequence(payload); ok {
		return fields, "vl64-ints", fmt.Sprintf("Decoded %d VL64 integer(s)", len(fields))
	}

	// 6. Fallback: hex summary
	return []DecodedField{
		{Label: "Bytes", Type: "binary", Value: fmt.Sprintf("%d bytes (%s)", len(payload), hexPreview(payload, 32))},
	}, "binary", "Binary payload (no text/VL64 structure detected)"
}

func tryDecodeOutgoingB64Stream(payload []byte) ([]DecodedField, bool) {
	pos := 0
	var fields []DecodedField
	idx := 0
	for pos < len(payload) {
		s, next, ok := readShockwaveOutString(payload, pos)
		if !ok || !isMostlyPrintable([]byte(s)) {
			break
		}
		idx++
		fields = append(fields, DecodedField{
			Label: fmt.Sprintf("String %d", idx),
			Type:  fmt.Sprintf("b64-str(%d)", len(s)),
			Value: s,
		})
		pos = next
	}
	if len(fields) == 0 {
		return nil, false
	}
	if pos < len(payload) {
		if pos*2 < len(payload) {
			return nil, false
		}
		appendRemainder(&fields, payload, pos)
	}
	return fields, true
}

func decodeStructuredText(payload []byte) []DecodedField {
	raw := strings.ToValidUTF8(string(payload), "")
	raw = strings.ReplaceAll(raw, "\r\n", "\r")
	raw = strings.ReplaceAll(raw, "\n", "\r")
	lines := strings.Split(raw, "\r")
	var fields []DecodedField
	n := 0
	for _, line := range lines {
		line = strings.TrimSuffix(line, "\x02")
		if line == "" {
			continue
		}
		n++
		if strings.Contains(line, "\t") {
			cols := strings.Split(line, "\t")
			fields = append(fields, DecodedField{
				Label: fmt.Sprintf("Record %d", n),
				Type:  fmt.Sprintf("%d cols", len(cols)),
				Value: strings.Join(cols, "  |  "),
			})
		} else {
			fields = append(fields, DecodedField{
				Label: fmt.Sprintf("Line %d", n),
				Type:  "text",
				Value: line,
			})
		}
	}
	return fields
}

func decodeMixedInStream(payload []byte) []DecodedField {
	// Split on 0x02 boundaries; inspect each chunk for printable text or leading VL64 ints.
	var fields []DecodedField
	pos := 0
	tok := 0
	for pos < len(payload) {
		end := pos
		for end < len(payload) && payload[end] != 0x02 {
			end++
		}
		chunk := payload[pos:end]
		hasDelim := end < len(payload) && payload[end] == 0x02

		if len(chunk) == 0 && hasDelim {
			tok++
			fields = append(fields, DecodedField{Label: fmt.Sprintf("Token %d", tok), Type: "string", Value: `"" (empty)`})
		} else if len(chunk) > 0 {
			// Check if chunk looks like printable string vs VL64 prefix + string
			if isMostlyPrintable(chunk) {
				tok++
				label := fmt.Sprintf("Token %d", tok)
				val := strings.ToValidUTF8(string(chunk), "")
				// If short and valid VL64, annotate possible int value too
				if len(chunk) <= 6 {
					if v, next, ok := readVL64(chunk, 0); ok && next == len(chunk) {
						fields = append(fields, DecodedField{
							Label: label,
							Type:  "str/vl64",
							Value: fmt.Sprintf("%q  (or VL64 int: %d)", val, v),
						})
					} else {
						fields = append(fields, DecodedField{Label: label, Type: "string", Value: val})
					}
				} else {
					fields = append(fields, DecodedField{Label: label, Type: "string", Value: val})
				}
			} else {
				tok++
				fields = append(fields, DecodedField{
					Label: fmt.Sprintf("Token %d", tok),
					Type:  "bytes",
					Value: hexPreview(chunk, 48),
				})
			}
		}

		pos = end
		if hasDelim {
			pos++
		}
	}
	return fields
}

func tryDecodeVL64Sequence(payload []byte) ([]DecodedField, bool) {
	pos := 0
	var fields []DecodedField
	idx := 0
	for pos < len(payload) {
		v, next, ok := readVL64(payload, pos)
		if !ok {
			return nil, false
		}
		idx++
		fields = append(fields, DecodedField{
			Label: fmt.Sprintf("Int %d", idx),
			Type:  "vl64",
			Value: strconv.Itoa(v),
		})
		pos = next
	}
	return fields, len(fields) > 0
}

func appendRemainder(fields *[]DecodedField, payload []byte, pos int) {
	if pos >= len(payload) {
		return
	}
	rem := payload[pos:]
	if isMostlyPrintable(rem) {
		*fields = append(*fields, DecodedField{
			Label: "Remaining",
			Type:  fmt.Sprintf("%d bytes", len(rem)),
			Value: strings.ToValidUTF8(string(rem), ""),
		})
		return
	}
	*fields = append(*fields, DecodedField{
		Label: "Remaining",
		Type:  fmt.Sprintf("%d bytes", len(rem)),
		Value: hexPreview(rem, 48),
	})
}

func isMostlyPrintable(b []byte) bool {
	if len(b) == 0 {
		return true
	}
	printable := 0
	for _, r := range string(b) {
		if unicode.IsPrint(r) || r == '\r' || r == '\n' || r == '\t' {
			printable++
		}
	}
	total := len([]rune(string(b)))
	return total > 0 && printable*10 >= total*9
}

func containsByte(b []byte, target byte) bool {
	for _, x := range b {
		if x == target {
			return true
		}
	}
	return false
}

func hexPreview(b []byte, maxBytes int) string {
	if len(b) <= maxBytes {
		return strings.ToUpper(hex.EncodeToString(b))
	}
	return strings.ToUpper(hex.EncodeToString(b[:maxBytes])) + "…"
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
