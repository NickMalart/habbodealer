package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	g "xabbo.b7c.io/goearth"
)

// FurniCatalogItem stores one deduplicated furni entry (1 row per unique class)
// with its most recently seen live object ID for OUT 1307 stall lookups.
type FurniCatalogItem struct {
	ClassName     string `json:"className"`
	Name          string `json:"name"`
	IconURL       string `json:"iconUrl,omitempty"`
	Kind          string `json:"kind"` // "Floor" or "Wall"
	ColorHex      string `json:"colorHex,omitempty"`
	ObjectID      string `json:"objectId"`
	LastRoomID    int    `json:"lastRoomId,omitempty"`
	LastRoomName  string `json:"lastRoomName,omitempty"`
	InCurrentRoom bool   `json:"inCurrentRoom"`
	BobbaValue    int    `json:"bobbaValue,omitempty"`
	BuyStandBest  int    `json:"buyStandBest,omitempty"`
	StallCount    int    `json:"stallCount,omitempty"`
	LowestPrice   int    `json:"lowestPrice,omitempty"`
	LastQueriedAt string `json:"lastQueriedAt,omitempty"`
	StallCached   bool   `json:"stallCached,omitempty"`
}

// StallLookupOffer is one store returned by IN 1307 for the Stall Finder modal.
type StallLookupOffer struct {
	RoomID    int    `json:"roomId"`
	RoomName  string `json:"roomName"`
	Owner     string `json:"owner"`
	PriceText string `json:"priceText"`
	PriceNum  int    `json:"priceNum"`
	IsCoin    bool   `json:"isCoin"`
}

// StallLookupResult holds the latest IN 1307 response for a specific furni class.
type StallLookupResult struct {
	ClassName   string             `json:"className"`
	Name        string             `json:"name"`
	IconURL     string             `json:"iconUrl,omitempty"`
	ObjectID    string             `json:"objectId"`
	Kind        string             `json:"kind"`
	BobbaValue  int                `json:"bobbaValue,omitempty"`
	TotalStalls int                `json:"totalStalls"`
	HasMore     bool               `json:"hasMore"`
	IsCached    bool               `json:"isCached,omitempty"`
	UpdatedAt   string             `json:"updatedAt"`
	Seq         uint64             `json:"seq"`
	Offers      []StallLookupOffer `json:"offers"`
}

// StallFinderState is returned to the Stall Finder tab.
type StallFinderState struct {
	Items            []FurniCatalogItem           `json:"items"`
	CurrentRoomCount int                          `json:"currentRoomCount"`
	TotalCount       int                          `json:"totalCount"`
	CurrentRoomName  string                       `json:"currentRoomName"`
	Results          map[string]StallLookupResult `json:"results"`
	LookupSeq        uint64                       `json:"lookupSeq"`
	Scanning         bool                         `json:"scanning"`
	ScanDone         int                          `json:"scanDone"`
	ScanTotal        int                          `json:"scanTotal"`
}

// FurniStallTarget identifies one item to query via OUT 1307.
type FurniStallTarget struct {
	Kind     string `json:"kind"`
	ObjectID string `json:"objectId"`
}

// FurniStallWant is one payment/exchange requirement inside an IN 1307 stall offer.
type FurniStallWant struct {
	ClassName string
	Amount    int
	Color     string
}

// FurniStallOffer is one seller room returned by IN 1307 (ORIGINS_FURNI_STALLS).
type FurniStallOffer struct {
	RoomID   int
	RoomName string
	Owner    string
	Wants    []FurniStallWant
}

// FurniStallsResponse is the decoded IN 1307 (handle_origins_furni_stalls) payload.
type FurniStallsResponse struct {
	Type        string
	ObjectID    int
	TotalStalls int
	HasMore     bool
	Offers      []FurniStallOffer
}

// sanitizeFurniObjectID strips any stray control bytes or non-digit characters
// (e.g. Shockwave \x02 delimiters on wall item IDs) so numeric IDs parse cleanly.
func sanitizeFurniObjectID(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func (a *App) recordFurniCatalogLocked(it RoomFurniItem) {
	if it.IsMarketStall {
		return
	}
	cls := strings.TrimSpace(it.ClassName)
	clsLow := strings.ToLower(cls)
	if clsLow == "" || clsLow == "post.it" || strings.HasPrefix(clsLow, "cf_") {
		return
	}
	id := sanitizeFurniObjectID(it.ID)
	if id == "" {
		return
	}
	if a.furniCatalog == nil {
		a.furniCatalog = make(map[string]FurniCatalogItem)
	}
	existing := a.furniCatalog[clsLow]
	existing.ClassName = cls
	existing.Name = formatFurniClassName(cls)
	existing.Kind = it.Kind
	if it.ColorHex != "" {
		existing.ColorHex = it.ColorHex
	}
	existing.ObjectID = id
	if a.currentRoom.ID > 0 {
		existing.LastRoomID = a.currentRoom.ID
		existing.LastRoomName = a.currentRoom.Name
	}
	a.furniCatalog[clsLow] = existing
}

func (a *App) saveFurniCatalogAsync() {
	a.mu.Lock()
	if a.furniCatalogPath == "" || a.furniSavePending {
		a.mu.Unlock()
		return
	}
	a.furniSavePending = true
	a.mu.Unlock()

	time.AfterFunc(1200*time.Millisecond, func() {
		a.mu.Lock()
		a.furniSavePending = false
		path := a.furniCatalogPath
		if path == "" {
			a.mu.Unlock()
			return
		}
		list := make([]FurniCatalogItem, 0, len(a.furniCatalog))
		for _, it := range a.furniCatalog {
			list = append(list, it)
		}
		a.mu.Unlock()

		if b, err := json.Marshal(list); err == nil {
			_ = os.WriteFile(path, b, 0600)
		}
	})
}

// buildCachedStallResultsLocked synthesizes StallLookupResult entries from
// persisted market records so known stalls are immediately available on startup.
func (a *App) buildCachedStallResultsLocked() map[string]StallLookupResult {
	cached := make(map[string]StallLookupResult)
	seenOffer := make(map[string]map[string]bool)

	for _, r := range a.marketRecords {
		if r.Stock <= 0 || r.RoomID <= 0 {
			continue
		}
		cls := strings.TrimSpace(r.ClassName)
		clsLow := strings.ToLower(cls)
		if clsLow == "" || clsLow == "post.it" || strings.HasPrefix(clsLow, "cf_") {
			continue
		}
		priceText := strings.TrimSpace(r.PriceText)
		if priceText == "" {
			priceText = "Listed on stall"
		}
		if seenOffer[clsLow] == nil {
			seenOffer[clsLow] = make(map[string]bool)
		}
		dedupeKey := fmt.Sprintf("%d|%s", r.RoomID, priceText)
		if seenOffer[clsLow][dedupeKey] {
			continue
		}
		seenOffer[clsLow][dedupeKey] = true

		isCoin := (r.IsCoinOffer || r.ExchangeIsCoin) && r.PriceNum > 0
		res := cached[clsLow]
		if res.ClassName == "" {
			res.ClassName = cls
			res.Name = formatFurniClassName(cls)
			res.Kind = r.Kind
			res.IsCached = true
		}
		if r.Timestamp != "" && (res.UpdatedAt == "" || r.Timestamp > res.UpdatedAt) {
			res.UpdatedAt = r.Timestamp
		}
		res.Offers = append(res.Offers, StallLookupOffer{
			RoomID:    r.RoomID,
			RoomName:  r.RoomName,
			Owner:     r.RoomOwner,
			PriceText: priceText,
			PriceNum:  r.PriceNum,
			IsCoin:    isCoin,
		})
		cached[clsLow] = res
	}

	for clsLow, res := range cached {
		sort.Slice(res.Offers, func(i, j int) bool {
			if res.Offers[i].IsCoin != res.Offers[j].IsCoin {
				return res.Offers[i].IsCoin
			}
			if res.Offers[i].IsCoin && res.Offers[i].PriceNum != res.Offers[j].PriceNum {
				return res.Offers[i].PriceNum < res.Offers[j].PriceNum
			}
			return res.Offers[i].RoomName < res.Offers[j].RoomName
		})
		res.TotalStalls = len(res.Offers)
		if res.UpdatedAt != "" {
			res.UpdatedAt = "saved " + res.UpdatedAt
		} else {
			res.UpdatedAt = "saved"
		}
		if entry, ok := a.lookupBobbaValueLocked(res.Name); ok {
			res.BobbaValue = entry.Value
		}
		cached[clsLow] = res
	}

	return cached
}

// GetStallFinderState returns deduplicated furni items (1 per class) + latest IN 1307 results
// (pre-populated with cached stalls from market_records.local.json).
func (a *App) GetStallFinderState() StallFinderState {
	a.mu.RLock()
	defer a.mu.RUnlock()

	cachedResults := a.buildCachedStallResultsLocked()

	// Find the highest active cash buy-stand payout per class so Stall Finder can snipe liquid staples.
	buyStandBestByClass := make(map[string]int)
	for _, r := range a.marketRecords {
		if r.RoomID <= 0 || r.Stock <= 0 || !r.IsCoinOffer || r.ExchangeIsCoin || r.OfferCoinValue <= 0 {
			continue
		}
		if cls, _, qty, coinChange, ok := extractSingleItemAndCoinReq(r); ok && qty > 0 {
			net := r.OfferCoinValue - coinChange
			if net > 0 {
				unit := net / qty
				clsLow := strings.ToLower(strings.TrimSpace(cls))
				if unit > buyStandBestByClass[clsLow] {
					buyStandBestByClass[clsLow] = unit
				}
			}
		}
	}

	// Map currently-in-room classes to a live object ID in the current room.
	inRoomByClass := make(map[string]RoomFurniItem)
	for _, it := range a.roomFurni {
		if it.IsMarketStall {
			continue
		}
		clsLow := strings.ToLower(strings.TrimSpace(it.ClassName))
		if clsLow == "" || clsLow == "post.it" || strings.HasPrefix(clsLow, "cf_") {
			continue
		}
		if _, exists := inRoomByClass[clsLow]; !exists {
			inRoomByClass[clsLow] = it
		}
	}

	items := make([]FurniCatalogItem, 0, len(a.furniCatalog)+len(inRoomByClass))
	seen := make(map[string]bool)
	currentRoomCount := 0

	buildItem := func(clsLow string, base FurniCatalogItem) FurniCatalogItem {
		if live, ok := inRoomByClass[clsLow]; ok {
			base.InCurrentRoom = true
			base.ObjectID = sanitizeFurniObjectID(live.ID)
			base.Kind = live.Kind
			if live.ColorHex != "" {
				base.ColorHex = live.ColorHex
			}
			currentRoomCount++
		} else {
			base.InCurrentRoom = false
			base.ObjectID = sanitizeFurniObjectID(base.ObjectID)
		}
		base.Name = formatFurniClassName(base.ClassName)
		if entry, ok := a.lookupBobbaValueLocked(base.Name); ok {
			base.BobbaValue = entry.Value
		}
		if best := buyStandBestByClass[clsLow]; best > 0 {
			base.BuyStandBest = best
		} else if bestByName := buyStandBestByClass[strings.ToLower(strings.TrimSpace(base.Name))]; bestByName > 0 {
			base.BuyStandBest = bestByName
		}
		res, hasRes := a.stallResultsByClass[clsLow]
		if !hasRes {
			res, hasRes = cachedResults[clsLow]
		}
		if hasRes {
			base.StallCount = res.TotalStalls
			base.LastQueriedAt = res.UpdatedAt
			base.StallCached = res.IsCached
			lowest := 0
			for _, off := range res.Offers {
				if off.IsCoin && off.PriceNum > 0 && (lowest == 0 || off.PriceNum < lowest) {
					lowest = off.PriceNum
				}
			}
			base.LowestPrice = lowest
		}
		return base
	}

	for clsLow, catItem := range a.furniCatalog {
		seen[clsLow] = true
		items = append(items, buildItem(clsLow, catItem))
	}
	for clsLow, live := range inRoomByClass {
		if seen[clsLow] {
			continue
		}
		items = append(items, buildItem(clsLow, FurniCatalogItem{
			ClassName:    live.ClassName,
			Name:         formatFurniClassName(live.ClassName),
			Kind:         live.Kind,
			ColorHex:     live.ColorHex,
			ObjectID:     sanitizeFurniObjectID(live.ID),
			LastRoomID:   a.currentRoom.ID,
			LastRoomName: a.currentRoom.Name,
		}))
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].InCurrentRoom != items[j].InCurrentRoom {
			return items[i].InCurrentRoom
		}
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})

	results := make(map[string]StallLookupResult, len(cachedResults)+len(a.stallResultsByClass))
	for k, v := range cachedResults {
		results[k] = v
	}
	for k, v := range a.stallResultsByClass {
		if entry, ok := a.lookupBobbaValueLocked(v.Name); ok {
			v.BobbaValue = entry.Value
		}
		results[k] = v
	}

	return StallFinderState{
		Items:            items,
		CurrentRoomCount: currentRoomCount,
		TotalCount:       len(items),
		CurrentRoomName:  a.currentRoom.Name,
		Results:          results,
		LookupSeq:        a.stallLookupSeq,
		Scanning:         a.furniStallScanTotal > 0 && a.furniStallScanDone < a.furniStallScanTotal,
		ScanDone:         a.furniStallScanDone,
		ScanTotal:        a.furniStallScanTotal,
	}
}

// parseOriginsFurniStalls1307 decodes IN 1307 (handle_origins_furni_stalls):
// type(str), id(vl64), stalls(vl64), more(vl64), offerCount(vl64),
// [roomId(vl64), room(str), owner(str), wantsCount(vl64), [class(str), amount(vl64), color(str)]...]
func parseOriginsFurniStalls1307(data []byte) (FurniStallsResponse, bool) {
	pos := 0
	typ, p1, ok1 := readShockwaveInString(data, pos)
	objID, p2, ok2 := readVL64(data, p1)
	totalStalls, p3, ok3 := readVL64(data, p2)
	moreInt, p4, ok4 := readVL64(data, p3)
	offerCount, cur, ok5 := readVL64(data, p4)
	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 || offerCount < 0 || offerCount > 500 {
		return FurniStallsResponse{}, false
	}

	offers := make([]FurniStallOffer, 0, offerCount)
	for i := 0; i < offerCount; i++ {
		roomID, q1, okA := readVL64(data, cur)
		roomName, q2, okB := readShockwaveInString(data, q1)
		owner, q3, okC := readShockwaveInString(data, q2)
		wantsCount, q4, okD := readVL64(data, q3)
		if !okA || !okB || !okC || !okD || wantsCount < 0 || wantsCount > 30 {
			break
		}
		cur = q4
		wants := make([]FurniStallWant, 0, wantsCount)
		validWants := true
		for j := 0; j < wantsCount; j++ {
			cls, r1, okW1 := readShockwaveInString(data, cur)
			amt, r2, okW2 := readVL64(data, r1)
			col, r3, okW3 := readShockwaveInString(data, r2)
			if !okW1 || !okW2 || !okW3 {
				validWants = false
				break
			}
			cur = r3
			wants = append(wants, FurniStallWant{
				ClassName: strings.TrimSpace(cls),
				Amount:    amt,
				Color:     strings.TrimSpace(col),
			})
		}
		if !validWants {
			break
		}
		offers = append(offers, FurniStallOffer{
			RoomID:   roomID,
			RoomName: strings.TrimSpace(roomName),
			Owner:    strings.TrimSpace(owner),
			Wants:    wants,
		})
	}

	return FurniStallsResponse{
		Type:        strings.TrimSpace(typ),
		ObjectID:    objID,
		TotalStalls: totalStalls,
		HasMore:     moreInt != 0,
		Offers:      offers,
	}, true
}

func (a *App) handleOriginsFurniStalls1307(data []byte, ts string) {
	resp, ok := parseOriginsFurniStalls1307(data)
	if !ok {
		return
	}

	objKey := strconv.Itoa(resp.ObjectID)
	a.mu.Lock()
	var item RoomFurniItem
	var foundItem bool
	var inCurrentRoom bool
	if rf, exists := a.roomFurni[objKey]; exists {
		item = rf
		foundItem = true
		inCurrentRoom = true
	} else if rf, exists := a.roomFurni["w:"+objKey]; exists {
		item = rf
		foundItem = true
		inCurrentRoom = true
	} else {
		for _, cat := range a.furniCatalog {
			if sanitizeFurniObjectID(cat.ObjectID) == objKey {
				item = RoomFurniItem{
					ID:        objKey,
					Kind:      cat.Kind,
					ClassName: cat.ClassName,
					Name:      cat.Name,
					ColorHex:  cat.ColorHex,
				}
				foundItem = true
				break
			}
		}
	}
	if !foundItem {
		kind := "Floor"
		if strings.EqualFold(resp.Type, "i") {
			kind = "Wall"
		}
		item = RoomFurniItem{
			ID:        objKey,
			Kind:      kind,
			ClassName: fmt.Sprintf("item_%d", resp.ObjectID),
			Name:      fmt.Sprintf("Item #%d", resp.ObjectID),
		}
	}

	displayName := formatFurniClassName(item.ClassName)
	clsLow := strings.ToLower(strings.TrimSpace(item.ClassName))
	lookupOffers := make([]StallLookupOffer, 0, len(resp.Offers))

	addedMarket := 0
	addedTour := 0
	for idx, off := range resp.Offers {
		if off.RoomID <= 0 {
			continue
		}
		if a.tourRooms == nil {
			a.tourRooms = make(map[int]TourRoom)
		}
		if _, exists := a.tourRooms[off.RoomID]; !exists {
			a.tourRooms[off.RoomID] = TourRoom{
				RoomID:      off.RoomID,
				Name:        off.RoomName,
				Owner:       off.Owner,
				Door:        "open",
				Selected:    true,
				StandsFound: 1,
				Status:      "Found via Stall Finder",
			}
			addedTour++
		}

		var priceParts []string
		var coinBreakdown []string
		priceNum := 0
		allExchangeCoins := len(off.Wants) > 0
		firstExClass := ""
		firstExColor := ""
		firstExQty := 0
		for _, w := range off.Wants {
			lbl, coinTotal, isCoin := formatExchangePrice(w.ClassName, w.Amount)
			if isCoin {
				priceNum += coinTotal
				unit := coinTotal
				if w.Amount > 0 {
					unit = coinTotal / w.Amount
				}
				coinBreakdown = append(coinBreakdown, fmt.Sprintf("%dx %dc", w.Amount, unit))
			} else {
				allExchangeCoins = false
				if firstExClass == "" {
					firstExClass = w.ClassName
					firstExColor = w.Color
					firstExQty = w.Amount
				}
			}
			priceParts = append(priceParts, lbl)
		}
		priceText := strings.Join(priceParts, " + ")
		if allExchangeCoins && priceNum > 0 {
			priceText = fmt.Sprintf("%dc (%s)", priceNum, strings.Join(coinBreakdown, " + "))
		}
		if priceText == "" {
			priceText = "Listed on stall"
		}

		lookupOffers = append(lookupOffers, StallLookupOffer{
			RoomID:    off.RoomID,
			RoomName:  off.RoomName,
			Owner:     off.Owner,
			PriceText: priceText,
			PriceNum:  priceNum,
			IsCoin:    allExchangeCoins && priceNum > 0,
		})

		rec := MarketOfferRecord{
			Key:              fmt.Sprintf("stall1307:%d:%s:%d", off.RoomID, clsLow, idx),
			Timestamp:        ts,
			RoomID:           off.RoomID,
			RoomName:         off.RoomName,
			RoomOwner:        off.Owner,
			StallID:          0,
			StallName:        "Market Stall (1307)",
			OfferID:          resp.ObjectID*1000 + idx,
			Stock:            1,
			Kind:             item.Kind,
			ClassName:        item.ClassName,
			Name:             displayName,
			ColorHex:         item.ColorHex,
			PriceText:        priceText,
			PriceNum:         priceNum,
			IsCoinOffer:      false,
			ExchangeIsCoin:   allExchangeCoins,
			ExchangeClass:    firstExClass,
			ExchangeColorRaw: firstExColor,
			ExchangeQty:      firstExQty,
			ExchangeReqCount: len(off.Wants),
		}
		a.upsertMarketRecordLocked(rec)
		addedMarket++
	}

	sort.Slice(lookupOffers, func(i, j int) bool {
		if lookupOffers[i].IsCoin != lookupOffers[j].IsCoin {
			return lookupOffers[i].IsCoin
		}
		if lookupOffers[i].IsCoin && lookupOffers[i].PriceNum != lookupOffers[j].PriceNum {
			return lookupOffers[i].PriceNum < lookupOffers[j].PriceNum
		}
		return lookupOffers[i].RoomName < lookupOffers[j].RoomName
	})

	a.stallLookupSeq++
	bobbaVal := 0
	if entry, ok := a.lookupBobbaValueLocked(displayName); ok {
		bobbaVal = entry.Value
	}
	if a.stallResultsByClass == nil {
		a.stallResultsByClass = make(map[string]StallLookupResult)
	}
	// If the server returned 0 stalls for an object ID that isn't in the current room,
	// keep any saved stalls from market_records visible instead of wiping them out.
	if resp.TotalStalls == 0 && !inCurrentRoom {
		cachedAll := a.buildCachedStallResultsLocked()
		if cachedRes, ok := cachedAll[clsLow]; ok && len(cachedRes.Offers) > 0 {
			cachedRes.ObjectID = objKey
			cachedRes.Kind = item.Kind
			cachedRes.BobbaValue = bobbaVal
			cachedRes.IsCached = true
			cachedRes.Seq = a.stallLookupSeq
			cachedRes.UpdatedAt = fmt.Sprintf("%s (0 live — showing saved)", ts)
			a.stallResultsByClass[clsLow] = cachedRes
			a.mu.Unlock()
			a.saveFurniCatalogAsync()
			return
		}
	}
	a.stallResultsByClass[clsLow] = StallLookupResult{
		ClassName:   item.ClassName,
		Name:        displayName,
		ObjectID:    objKey,
		Kind:        item.Kind,
		BobbaValue:  bobbaVal,
		TotalStalls: resp.TotalStalls,
		HasMore:     resp.HasMore,
		IsCached:    false,
		UpdatedAt:   ts,
		Seq:         a.stallLookupSeq,
		Offers:      lookupOffers,
	}
	a.mu.Unlock()

	if addedMarket > 0 {
		a.saveMarketRecordsAsync()
	}
	if addedTour > 0 {
		a.saveTourRoomsAsync()
	}
	a.saveFurniCatalogAsync()
}

// QueryFurniStalls sends OUT 1307 (ORIGINS_FURNI_STALLS) for a single furni item.
func (a *App) QueryFurniStalls(kind string, objectID string) error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	cleanID := sanitizeFurniObjectID(objectID)
	id, err := strconv.Atoi(cleanID)
	if err != nil || id <= 0 {
		return fmt.Errorf("invalid furni object ID: %q", objectID)
	}
	typ := "s"
	if strings.EqualFold(strings.TrimSpace(kind), "wall") || strings.EqualFold(strings.TrimSpace(kind), "i") {
		typ = "i"
	}
	payload := append(encodeB64StringPayload(typ), encodeVL64Payload(id)...)
	a.ext.Send(g.Out.Id("PW_ORIGINS_FURNI_STALLS"), payload)
	return nil
}

// FindItemStallsSmart queries OUT 1307 immediately if the item is in the current room.
// If the item is not in the current room but we previously saw it in another room,
// it jumps to that room first and automatically runs OUT 1307 once the room loads.
func (a *App) FindItemStallsSmart(className string, kind string, objectID string) (string, error) {
	if a.ext == nil {
		return "", fmt.Errorf("not connected to G-Earth")
	}
	clsLow := strings.ToLower(strings.TrimSpace(className))

	a.mu.Lock()
	// 1. Check if this class is already live in the current room.
	for _, it := range a.roomFurni {
		if it.IsMarketStall {
			continue
		}
		if strings.ToLower(strings.TrimSpace(it.ClassName)) == clsLow {
			liveKind := it.Kind
			liveID := sanitizeFurniObjectID(it.ID)
			a.pendingStallLookupRoomID = 0
			a.pendingStallLookupClass = ""
			a.pendingStallLookupKind = ""
			a.pendingStallLookupObjID = ""
			a.mu.Unlock()
			if err := a.QueryFurniStalls(liveKind, liveID); err != nil {
				return "", err
			}
			return "", nil
		}
	}

	// 2. Not in current room — find a previously seen room for this item.
	targetRoomID := 0
	targetRoomName := ""
	targetKind := kind
	targetObjID := sanitizeFurniObjectID(objectID)
	if cat, ok := a.furniCatalog[clsLow]; ok {
		if cat.LastRoomID > 0 {
			targetRoomID = cat.LastRoomID
			targetRoomName = cat.LastRoomName
		}
		if targetKind == "" {
			targetKind = cat.Kind
		}
		if targetObjID == "" {
			targetObjID = sanitizeFurniObjectID(cat.ObjectID)
		}
	}
	if targetRoomID == 0 {
		for _, r := range a.marketRecords {
			if r.RoomID > 0 && strings.ToLower(strings.TrimSpace(r.ClassName)) == clsLow {
				targetRoomID = r.RoomID
				targetRoomName = r.RoomName
				break
			}
		}
	}

	alreadyInTarget := targetRoomID > 0 && a.currentRoom.ID == targetRoomID
	if targetRoomID > 0 && !alreadyInTarget {
		a.pendingStallLookupRoomID = targetRoomID
		a.pendingStallLookupClass = clsLow
		a.pendingStallLookupKind = targetKind
		a.pendingStallLookupObjID = targetObjID
		a.mu.Unlock()
		if err := a.GoToRoom(targetRoomID); err != nil {
			a.mu.Lock()
			a.pendingStallLookupRoomID = 0
			a.pendingStallLookupClass = ""
			a.mu.Unlock()
			return "", err
		}
		if strings.TrimSpace(targetRoomName) != "" {
			return fmt.Sprintf("Jumping to %s (#%d) to search live stalls…", targetRoomName, targetRoomID), nil
		}
		return fmt.Sprintf("Jumping to Room #%d to search live stalls…", targetRoomID), nil
	}

	a.pendingStallLookupRoomID = 0
	a.pendingStallLookupClass = ""
	a.pendingStallLookupKind = ""
	a.pendingStallLookupObjID = ""
	a.mu.Unlock()

	if err := a.QueryFurniStalls(targetKind, targetObjID); err != nil {
		return "", err
	}
	return "", nil
}

// QueryFurniStallsList gently queries OUT 1307 for any caller-supplied list of items
// (e.g. visible filtered rows, all saved items, or Bobba rares only).
func (a *App) QueryFurniStallsList(targets []FurniStallTarget) (int, error) {
	if a.ext == nil {
		return 0, fmt.Errorf("not connected to G-Earth")
	}
	seen := make(map[string]bool)
	queue := make([]FurniStallTarget, 0, len(targets))
	for _, t := range targets {
		id := sanitizeFurniObjectID(t.ObjectID)
		if id == "" || seen[id] {
			continue
		}
		if n, err := strconv.Atoi(id); err != nil || n <= 0 {
			continue
		}
		seen[id] = true
		queue = append(queue, FurniStallTarget{Kind: t.Kind, ObjectID: id})
	}
	if len(queue) == 0 {
		return 0, fmt.Errorf("no valid items to scan")
	}

	a.mu.Lock()
	a.furniStallScanGen++
	gen := a.furniStallScanGen
	a.furniStallScanDone = 0
	a.furniStallScanTotal = len(queue)
	a.mu.Unlock()

	go func() {
		for idx, t := range queue {
			a.mu.RLock()
			stillActive := a.furniStallScanGen == gen
			a.mu.RUnlock()
			if !stillActive {
				return
			}
			_ = a.QueryFurniStalls(t.Kind, t.ObjectID)
			a.mu.Lock()
			if a.furniStallScanGen == gen {
				a.furniStallScanDone = idx + 1
				if a.furniStallScanDone >= a.furniStallScanTotal {
					a.furniStallScanTotal = 0
				}
			}
			a.mu.Unlock()
			if idx+1 < len(queue) {
				time.Sleep(900 * time.Millisecond)
			}
		}
	}()

	return len(queue), nil
}

// QueryAllRoomFurniStalls gently queries OUT 1307 for every unique furni class currently in the room.
func (a *App) QueryAllRoomFurniStalls() (int, error) {
	a.mu.RLock()
	seen := make(map[string]bool)
	var targets []FurniStallTarget
	for _, it := range a.roomFurni {
		if it.IsMarketStall {
			continue
		}
		clsLow := strings.ToLower(strings.TrimSpace(it.ClassName))
		if clsLow == "" || clsLow == "post.it" || strings.HasPrefix(clsLow, "cf_") {
			continue
		}
		if seen[clsLow] {
			continue
		}
		seen[clsLow] = true
		targets = append(targets, FurniStallTarget{Kind: it.Kind, ObjectID: it.ID})
	}
	a.mu.RUnlock()
	if len(targets) == 0 {
		return 0, fmt.Errorf("no queryable furni in current room")
	}
	return a.QueryFurniStallsList(targets)
}

// StopFurniStallScan stops an in-progress furni stall lookup batch.
func (a *App) StopFurniStallScan() {
	a.mu.Lock()
	a.furniStallScanGen++
	a.furniStallScanDone = 0
	a.furniStallScanTotal = 0
	a.mu.Unlock()
}

func (a *App) findKnownStallForItemLocked(roomID int, className string) int {
	clsLow := strings.ToLower(strings.TrimSpace(className))
	if roomID <= 0 || clsLow == "" {
		return 0
	}
	for _, r := range a.marketRecords {
		if r.RoomID == roomID && r.StallID > 0 && r.Stock > 0 && strings.ToLower(strings.TrimSpace(r.ClassName)) == clsLow {
			return r.StallID
		}
	}
	return 0
}

// GoToRoomAndFindItemStall jumps to roomID and automatically opens the stand selling className.
// If the stand ID is already known from Market Watcher, it opens it directly; otherwise it
// scans the room's stands upon arrival and pops open the first matching stand.
func (a *App) GoToRoomAndFindItemStall(roomID int, className string) (string, error) {
	if a.ext == nil {
		return "", fmt.Errorf("not connected to G-Earth")
	}
	if roomID <= 0 {
		return "", fmt.Errorf("invalid room ID: %d", roomID)
	}
	clsLow := strings.ToLower(strings.TrimSpace(className))

	a.mu.Lock()
	knownStallID := a.findKnownStallForItemLocked(roomID, clsLow)
	alreadyInRoom := a.currentRoom.ID == roomID
	if knownStallID == 0 && clsLow != "" {
		a.pendingFindStallRoomID = roomID
		a.pendingFindStallClass = clsLow
	} else {
		a.pendingFindStallRoomID = 0
		a.pendingFindStallClass = ""
	}
	a.mu.Unlock()

	if knownStallID > 0 {
		if err := a.GoToRoomAndOpenStall(roomID, knownStallID); err != nil {
			return "", err
		}
		return fmt.Sprintf("Opening Stand #%d", knownStallID), nil
	}
	if alreadyInRoom {
		if clsLow != "" {
			if err := a.ScanRoomStalls(); err != nil {
				return "", err
			}
			return "Scanning room stands to open matching stall…", nil
		}
		return "Already in room", nil
	}
	if err := a.GoToRoom(roomID); err != nil {
		return "", err
	}
	return "Going to room & finding matching stall…", nil
}
