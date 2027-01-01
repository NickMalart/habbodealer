package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var (
	hcb1Key0        = []byte("habbo-origins-local-packed-cast-key-v1")
	furniIconMu     sync.RWMutex
	furniIconCache  = make(map[string]string) // baseClass -> "data:image/png;base64,..." ("" if not found)
	furniBundlesDir string
	furniDirOnce    sync.Once
)

func getFurniBundlesDir() string {
	furniDirOnce.Do(func() {
		if cfgDir, err := os.UserConfigDir(); err == nil && cfgDir != "" {
			cand := filepath.Join(cfgDir, "Habbo", "Origins", "furniture-cache", "bundles")
			if info, err := os.Stat(cand); err == nil && info.IsDir() {
				furniBundlesDir = cand
			}
		}
	})
	return furniBundlesDir
}

type hcb1Meta struct {
	Encoding string `json:"encoding"`
	Nonce    string `json:"nonce"`
	Assets   []struct {
		ID     string `json:"id"`
		Offset int    `json:"offset"`
		Length int    `json:"length"`
	} `json:"assets"`
	Bundle struct {
		Members struct {
			Bitmaps []struct {
				Name   string `json:"name"`
				Width  int    `json:"width"`
				Height int    `json:"height"`
				Files  struct {
					PNG string `json:"png"`
				} `json:"files"`
			} `json:"bitmaps"`
		} `json:"members"`
	} `json:"bundle"`
}

func decryptHCB1Slice(raw []byte, offset int, nonce []byte) []byte {
	out := make([]byte, len(raw))
	var curBlk uint64 = ^uint64(0)
	var blockKey [32]byte
	var buf [38 + 16 + 8]byte // key0 (38) + nonce (up to 16) + be64 (8)
	nLen := len(nonce)
	for i := 0; i < len(raw); i++ {
		pos := uint64(offset + i)
		blk := pos / 32
		if blk != curBlk {
			curBlk = blk
			if len(hcb1Key0)+nLen+8 <= len(buf) {
				copy(buf[:], hcb1Key0)
				copy(buf[len(hcb1Key0):], nonce)
				binary.BigEndian.PutUint64(buf[len(hcb1Key0)+nLen:], blk)
				blockKey = sha256.Sum256(buf[:len(hcb1Key0)+nLen+8])
			} else {
				tmp := make([]byte, len(hcb1Key0)+nLen+8)
				copy(tmp, hcb1Key0)
				copy(tmp[len(hcb1Key0):], nonce)
				binary.BigEndian.PutUint64(tmp[len(hcb1Key0)+nLen:], blk)
				blockKey = sha256.Sum256(tmp)
			}
		}
		out[i] = raw[i] ^ blockKey[pos%32]
	}
	return out
}

func extractFurniIconFromHCB1(data []byte) ([]byte, bool) {
	if len(data) < 12 || string(data[:8]) != "HABBOCB1" {
		return nil, false
	}
	jlen := int(binary.BigEndian.Uint32(data[8:12]))
	if jlen <= 0 || 12+jlen > len(data) {
		return nil, false
	}
	var meta hcb1Meta
	if err := json.Unmarshal(data[12:12+jlen], &meta); err != nil {
		return nil, false
	}
	if meta.Encoding != "xor-sha256-v1" || meta.Nonce == "" {
		return nil, false
	}
	nonce, err := hex.DecodeString(meta.Nonce)
	if err != nil || len(nonce) == 0 {
		return nil, false
	}

	assetByID := make(map[string]struct{ off, ln int }, len(meta.Assets))
	for _, a := range meta.Assets {
		assetByID[a.ID] = struct{ off, ln int }{a.Offset, a.Length}
	}

	// Pick the best icon bitmap: prefer *_small / *_icon, then s_*, then first non-shadow bitmap.
	bestScore := -1
	bestAssetID := ""
	for _, bm := range meta.Bundle.Members.Bitmaps {
		pngRef := strings.TrimPrefix(bm.Files.PNG, "packed:")
		if pngRef == "" {
			continue
		}
		if _, ok := assetByID[pngRef]; !ok {
			continue
		}
		low := strings.ToLower(bm.Name)
		score := 10
		if strings.Contains(low, "_sd_") || strings.HasSuffix(low, "_sd") || strings.Contains(low, "shadow") {
			score = 1
		} else if strings.HasSuffix(low, "_small") || strings.HasSuffix(low, "_icon") {
			score = 100
		} else if strings.HasPrefix(low, "s_") {
			score = 60
		}
		if score > bestScore {
			bestScore = score
			bestAssetID = pngRef
		}
	}
	if bestAssetID == "" {
		return nil, false
	}
	loc := assetByID[bestAssetID]
	start := 12 + jlen + loc.off
	end := start + loc.ln
	if start < 12+jlen || end > len(data) || loc.ln <= 8 {
		return nil, false
	}
	pngBytes := decryptHCB1Slice(data[start:end], loc.off, nonce)
	if len(pngBytes) < 8 || string(pngBytes[:8]) != "\x89PNG\r\n\x1a\n" {
		return nil, false
	}
	return pngBytes, true
}

func loadFurniIconDataURL(className string) string {
	base := strings.ToLower(strings.TrimSpace(className))
	if idx := strings.IndexByte(base, '*'); idx != -1 {
		base = base[:idx]
	}
	if base == "" {
		return ""
	}
	furniIconMu.RLock()
	if cached, ok := furniIconCache[base]; ok {
		furniIconMu.RUnlock()
		return cached
	}
	furniIconMu.RUnlock()

	result := ""
	if dir := getFurniBundlesDir(); dir != "" {
		bundleDir := filepath.Join(dir, base)
		if entries, err := os.ReadDir(bundleDir); err == nil {
			for _, e := range entries {
				if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".hcb") {
					continue
				}
				if raw, err := os.ReadFile(filepath.Join(bundleDir, e.Name())); err == nil {
					if pngBytes, ok := extractFurniIconFromHCB1(raw); ok {
						result = "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes)
						break
					}
				}
			}
		}
	}

	furniIconMu.Lock()
	furniIconCache[base] = result
	furniIconMu.Unlock()
	return result
}

var (
	furniNameToClassOnce sync.Once
	furniNameToClass     map[string]string
)

func getFurniNameToClass() map[string]string {
	furniNameToClassOnce.Do(func() {
		names := getFurniNames()
		furniNameToClass = make(map[string]string, len(names))
		for cls, disp := range names {
			key := strings.ToLower(strings.TrimSpace(disp))
			if key == "" {
				continue
			}
			// Prefer exact base classes over suffixed variants when multiple share a display name.
			if prev, exists := furniNameToClass[key]; !exists || (strings.Contains(prev, "*") && !strings.Contains(cls, "*")) {
				furniNameToClass[key] = cls
			}
		}
	})
	return furniNameToClass
}

// GetFurniIcons returns base64 PNG data URLs for a batch of furni class names or display names.
// Results are cached in memory on both Go and JS sides so polling stays lightweight.
func (a *App) GetFurniIcons(keys []string) map[string]string {
	out := make(map[string]string, len(keys))
	nameMap := getFurniNameToClass()
	for _, raw := range keys {
		k := strings.TrimSpace(raw)
		if k == "" {
			continue
		}
		if _, done := out[k]; done {
			continue
		}
		url := loadFurniIconDataURL(k)
		if url == "" {
			if cls, ok := nameMap[strings.ToLower(k)]; ok {
				url = loadFurniIconDataURL(cls)
			}
		}
		out[k] = url
	}
	return out
}
