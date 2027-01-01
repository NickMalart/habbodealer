package main

import (
	"encoding/hex"
	"regexp"
	"sort"
	"strings"
)

var (
	figureRegex          = regexp.MustCompile(`^(hr|hd|ch|lg|sh|ea|ha|fa|ca|wa|he|cc|cp)-\d+-\d+`)
	mottoSkipRegex       = regexp.MustCompile(`^[A-Z]{3,4}\d`)
	alphaLowerUpperRegex = regexp.MustCompile(`^[a-z]+[A-Z]$`)
)

type rawField struct {
	raw []byte
	str string
}

// cleanASCII preserves printable ASCII and 0x7F because Shockwave/Keystone
// VL64 continuation bytes span 0x40..0x7F.
func cleanASCII(data []byte) string {
	var sb strings.Builder
	sb.Grow(len(data))
	for _, b := range data {
		if b >= 32 && b <= 127 {
			sb.WriteByte(b)
		}
	}
	return strings.TrimSpace(sb.String())
}

func splitPacketFields(packet []byte) []rawField {
	parts := []rawField{}
	rawParts := bytesSplit(packet, 2)
	for _, part := range rawParts {
		parts = append(parts, rawField{
			raw: part,
			str: cleanASCII(part),
		})
	}
	return parts
}

func bytesSplit(s []byte, sep byte) [][]byte {
	var res [][]byte
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == sep {
			res = append(res, s[start:i])
			start = i + 1
		}
	}
	res = append(res, s[start:])
	return res
}

func vl64ChunkLength(text string) int {
	if len(text) == 0 {
		return 0
	}
	length := int((text[0] >> 3) & 7)
	if length <= 0 {
		length = 1
	}
	return length
}

func decodeVL64Bytes(chunk []byte) int {
	if len(chunk) == 0 {
		return 0
	}
	first := int(chunk[0])
	totalBytes := (first >> 3) & 7
	if totalBytes <= 0 {
		totalBytes = 1
	}
	if totalBytes > len(chunk) {
		totalBytes = len(chunk)
	}
	negative := (first & 4) != 0
	value := first & 3
	shift := 2
	for i := 1; i < totalBytes; i++ {
		value |= int(chunk[i]&0x3F) << shift
		shift += 6
	}
	if negative {
		value = -value
	}
	return value
}

func decodeVL64(chunk string) int {
	return decodeVL64Bytes([]byte(chunk))
}

func prefixCountFromLiveBlock(text string) int {
	if len(text) == 0 {
		return 3
	}
	if vl64ChunkLength(text) == 2 {
		return 6
	}
	return 3
}

func readFixedVL64Prefix(text string, count int) ([]string, string) {
	var parts []string
	remaining := text
	for i := 0; i < count; i++ {
		if len(remaining) == 0 {
			break
		}
		length := vl64ChunkLength(remaining)
		if length > len(remaining) {
			length = len(remaining)
		}
		current := remaining[:length]
		parts = append(parts, current)
		remaining = remaining[length:]
	}
	return parts, remaining
}

func isAllAlpha(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		b := s[i]
		if !((b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')) {
			return false
		}
	}
	return true
}

func isAlphaByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func extractEntityAndUsername(nameBlock string, nameBlockRaw []byte) (entityID, chatIDRaw, tradeIDRaw, username, tokenHex string, chatID, tradeID int) {
	working := nameBlock
	if strings.HasPrefix(working, "@\\") {
		working = working[2:]
	}

	numInts := prefixCountFromLiveBlock(working)
	parsedInts, remaining := readFixedVL64Prefix(working, numInts)

	if len(remaining) == 0 && len(parsedInts) > 0 {
		remaining = parsedInts[len(parsedInts)-1]
		parsedInts = parsedInts[:len(parsedInts)-1]
	}

	if len(remaining) <= 2 && len(parsedInts) > 0 {
		for len(parsedInts) > 0 && isAllAlpha(parsedInts[len(parsedInts)-1]) {
			candidate := parsedInts[len(parsedInts)-1]
			if alphaLowerUpperRegex.MatchString(candidate) {
				break
			}
			remaining = candidate + remaining
			parsedInts = parsedInts[:len(parsedInts)-1]
		}
	}

	if len(parsedInts) > 0 && len(remaining) > 0 {
		lastChunk := parsedInts[len(parsedInts)-1]
		if len(lastChunk) <= 2 && isAllAlpha(lastChunk) && isAlphaByte(remaining[0]) {
			remaining = lastChunk + remaining
			parsedInts = parsedInts[:len(parsedInts)-1]
		}
	}

	if len(parsedInts) >= 2 {
		chatIDRaw = parsedInts[len(parsedInts)-2]
	}
	if len(parsedInts) >= 1 {
		tradeIDRaw = parsedInts[len(parsedInts)-1]
	}
	entityID = strings.Join(parsedInts, "")

	if len(nameBlockRaw) > 0 {
		end := 4
		if len(nameBlockRaw) < 4 {
			end = len(nameBlockRaw)
		}
		tokenHex = hex.EncodeToString(nameBlockRaw[:end])
	}

	chatID = decodeVL64(chatIDRaw)
	tradeID = decodeVL64(tradeIDRaw)
	username = remaining
	return
}

type users28Reader struct {
	data []byte
	pos  int
}

func (r *users28Reader) readVL64() (int, []byte, bool) {
	if r.pos >= len(r.data) {
		return 0, nil, false
	}
	first := r.data[r.pos]
	if first < 0x40 || first > 0x7F {
		return 0, nil, false
	}
	totalBytes := int((first >> 3) & 7)
	if totalBytes <= 0 || totalBytes > 6 {
		return 0, nil, false
	}
	if r.pos+totalBytes > len(r.data) {
		return 0, nil, false
	}
	raw := r.data[r.pos : r.pos+totalBytes]
	for i := 1; i < totalBytes; i++ {
		if raw[i] < 0x40 || raw[i] > 0x7F {
			return 0, nil, false
		}
	}
	r.pos += totalBytes
	return decodeVL64Bytes(raw), raw, true
}

func (r *users28Reader) readString() (string, bool) {
	if r.pos > len(r.data) {
		return "", false
	}
	for i := r.pos; i < len(r.data); i++ {
		if r.data[i] == 0x02 {
			s := string(r.data[r.pos:i])
			r.pos = i + 1
			return s, true
		}
	}
	return "", false
}

// parseUsers28Keystone parses the exact Habbo Origins Keystone USERS[28] wire
// layout verified from hh_room/Room Handler Class::handle_users in scripts.bin:
//
//	count (VL64)
//	for each entity:
//	  chatID (VL64)
//	  tradeID (VL64)
//	  username, figure, sex, motto (0x02-terminated strings)
//	  x (VL64), y (VL64), z (0x02-terminated string)
//	  poolFigure, badge (0x02-terminated strings)
//	  entityType (VL64):
//	    1 (user/pelle):
//	      expression, action (0x02-terminated strings)
//	      direction, furni, plate (VL64)
//	      hasTitle (VL64) -> if != 0:
//	        code, displayText (0x02-terminated strings)
//	        isPrefix (VL64)
//	        joinText (0x02-terminated string)
//	    2 (pet): no extra fields
//	    3 or 4 (bot): interactionID (VL64)
//	    other: no extra fields
//	trailing:
//	  petLinks: count (VL64), count * (id VL64, ownerId VL64)
//	  clientSurfaces: count (VL64), count * (id VL64, surface VL64)
func parseUsers28Keystone(packet []byte) ([]ParsedUsers28User, bool) {
	data := packet
	if len(data) >= 2 && data[0] == '@' && data[1] == '\\' {
		data = data[2:]
	}
	if len(data) == 0 {
		return nil, false
	}

	r := &users28Reader{data: data}
	count, _, ok := r.readVL64()
	if !ok || count < 0 || count > 500 {
		return nil, false
	}
	if count == 0 {
		return []ParsedUsers28User{}, true
	}

	users := make([]ParsedUsers28User, 0, count)
	for i := 0; i < count; i++ {
		entityStart := r.pos
		chatID, chatRaw, ok := r.readVL64()
		if !ok {
			return nil, false
		}
		tradeID, tradeRaw, ok := r.readVL64()
		if !ok {
			return nil, false
		}
		username, ok := r.readString()
		if !ok {
			return nil, false
		}
		nameBlockEnd := r.pos - 1 // exclude 0x02 delimiter

		figure, ok := r.readString()
		if !ok {
			return nil, false
		}
		sex, ok := r.readString()
		if !ok {
			return nil, false
		}
		motto, ok := r.readString()
		if !ok {
			return nil, false
		}
		if _, _, ok := r.readVL64(); !ok { // x
			return nil, false
		}
		if _, _, ok := r.readVL64(); !ok { // y
			return nil, false
		}
		if _, ok := r.readString(); !ok { // z (height)
			return nil, false
		}
		if _, ok := r.readString(); !ok { // poolFigure
			return nil, false
		}
		if _, ok := r.readString(); !ok { // badge
			return nil, false
		}
		entityType, _, ok := r.readVL64()
		if !ok {
			return nil, false
		}

		isHuman := true
		switch entityType {
		case 1: // human user / pelle
			if _, ok := r.readString(); !ok { // infostand expression
				return nil, false
			}
			if _, ok := r.readString(); !ok { // infostand action
				return nil, false
			}
			if _, _, ok := r.readVL64(); !ok { // infostand direction
				return nil, false
			}
			if _, _, ok := r.readVL64(); !ok { // infostand furni
				return nil, false
			}
			if _, _, ok := r.readVL64(); !ok { // infostand plate
				return nil, false
			}
			hasTitle, _, ok := r.readVL64()
			if !ok {
				return nil, false
			}
			if hasTitle != 0 {
				if _, ok := r.readString(); !ok { // title code
					return nil, false
				}
				if _, ok := r.readString(); !ok { // title displayText
					return nil, false
				}
				if _, _, ok := r.readVL64(); !ok { // title isPrefix
					return nil, false
				}
				if _, ok := r.readString(); !ok { // title joinText
					return nil, false
				}
			}
		case 2: // pet — no extra fields
			isHuman = false
		case 3, 4: // bot — 1 VL64 interactionID
			isHuman = false
			if _, _, ok := r.readVL64(); !ok {
				return nil, false
			}
		default:
			// Other entity types carry no extra fields in handle_users.
		}

		if !isHuman {
			continue
		}

		cleanName := strings.TrimSpace(username)
		if cleanName == "" {
			continue
		}

		tokenHex := ""
		if len(tradeRaw) > 0 {
			tokenHex = hex.EncodeToString(tradeRaw)
		}

		users = append(users, ParsedUsers28User{
			Username:     cleanName,
			TradeID:      tradeID,
			TradeIDRaw:   string(tradeRaw),
			ChatID:       chatID,
			ChatIDRaw:    string(chatRaw),
			EntityID:     string(chatRaw) + string(tradeRaw),
			Figure:       strings.TrimSpace(figure),
			Sex:          strings.TrimSpace(sex),
			Motto:        strings.TrimSpace(motto),
			TokenHex:     tokenHex,
			RawNameBlock: string(data[entityStart:nameBlockEnd]),
		})
	}

	sortUsers28(users)
	return users, true
}

func sortUsers28(users []ParsedUsers28User) {
	sort.Slice(users, func(i, j int) bool {
		if users[i].ChatID != users[j].ChatID {
			return users[i].ChatID < users[j].ChatID
		}
		if users[i].TradeID != users[j].TradeID {
			return users[i].TradeID < users[j].TradeID
		}
		return users[i].Username < users[j].Username
	})
}

// ParseUsers28 parses raw packet bytes for USERS[28] or SPACENODEUSERS[154]
// natively in Go without invoking external Python processes.
func ParseUsers28(packet []byte) ([]ParsedUsers28User, error) {
	if users, ok := parseUsers28Keystone(packet); ok {
		return users, nil
	}

	fields := splitPacketFields(packet)
	var users []ParsedUsers28User

	for i, field := range fields {
		if !figureRegex.MatchString(field.str) {
			continue
		}

		nameBlockStr := ""
		var nameBlockRaw []byte
		if i > 0 {
			nameBlockStr = fields[i-1].str
			nameBlockRaw = fields[i-1].raw
		}

		entityID, chatIDRaw, tradeIDRaw, username, tokenHex, chatID, tradeID := extractEntityAndUsername(nameBlockStr, nameBlockRaw)

		sex := ""
		if i+1 < len(fields) {
			sex = fields[i+1].str
		}

		motto := ""
		if i+2 < len(fields) {
			candidate := fields[i+2].str
			if len(candidate) > 5 && !mottoSkipRegex.MatchString(candidate) && candidate != "Istd" && candidate != "std" {
				motto = candidate
			}
		}

		users = append(users, ParsedUsers28User{
			Username:     username,
			TradeID:      tradeID,
			TradeIDRaw:   tradeIDRaw,
			ChatID:       chatID,
			ChatIDRaw:    chatIDRaw,
			EntityID:     entityID,
			Figure:       field.str,
			Sex:          sex,
			Motto:        motto,
			TokenHex:     tokenHex,
			RawNameBlock: nameBlockStr,
		})
	}

	sortUsers28(users)
	return users, nil
}
