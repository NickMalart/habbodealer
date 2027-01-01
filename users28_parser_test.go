package main

import (
	"encoding/hex"
	"testing"
)

func TestExtractEntityAndUsername(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"JCequils", "JCequils"},
		{"]@NiArab", "iArab"},
		{"RScizMDubbo", "Dubbo"},
		{"8-Bit", "8-Bit"},
		{"normalUsername", "normalUsername"},
	}

	for _, tt := range tests {
		_, _, _, got, _, _, _ := extractEntityAndUsername(tt.input, nil)
		if got != tt.want {
			t.Errorf("extractEntityAndUsername(%q) returned username %q, want %q", tt.input, got, tt.want)
		}
	}
}

func mustDecodeHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatalf("hex.DecodeString failed: %v", err)
	}
	return b
}

func TestParseUsers28KeystonePackets(t *testing.T) {
	t.Run("Uniclo with 0x7F byte in VL64 trade_id (with and without header)", func(t *testing.T) {
		full := mustDecodeHex(t, "405c49507b60637f4d556e69636c6f0268722d3130352d313036362e68642d3230362d313030312e63682d3233352d313238392e6c672d3237352d313238392e73682d3330302d313234382e68612d313030342d313330392e65612d313430332d313330392e66612d313230382d31333039026d02024b5141302e300202424c4e0249737464027374640250414848484849507b48")
		for _, pkt := range [][]byte{full, full[2:]} {
			users, err := ParseUsers28(pkt)
			if err != nil {
				t.Fatalf("ParseUsers28 error: %v", err)
			}
			if len(users) != 1 {
				t.Fatalf("got %d users, want 1", len(users))
			}
			u := users[0]
			if u.Username != "Uniclo" {
				t.Errorf("Username = %q, want %q", u.Username, "Uniclo")
			}
			if u.ChatID != 236 {
				t.Errorf("ChatID = %d, want 236", u.ChatID)
			}
			if u.TradeID != 229260 {
				t.Errorf("TradeID = %d, want 229260", u.TradeID)
			}
			if u.Sex != "m" {
				t.Errorf("Sex = %q, want %q", u.Sex, "m")
			}
		}
	})

	t.Run("Dabz with ChatID 0", func(t *testing.T) {
		pkt := mustDecodeHex(t, "405c4948636474444461627a0268722d3637382d313130322e68642d3138302d313030372e63682d3838372d313236362e6c672d3238352d313236362e73682d3930352d313236362e68612d323230392d312e65612d313430332d313238392e66612d313230312d312e63612d313830322d312e77612d323030322d31026d0241206461622061206461790252425143302e3002024653480249737464026372722e39025041524750554848494848")
		users, err := ParseUsers28(pkt[2:])
		if err != nil {
			t.Fatalf("ParseUsers28 error: %v", err)
		}
		if len(users) != 1 {
			t.Fatalf("got %d users, want 1", len(users))
		}
		u := users[0]
		if u.Username != "Dabz" {
			t.Errorf("Username = %q, want %q", u.Username, "Dabz")
		}
		if u.ChatID != 0 {
			t.Errorf("ChatID = %d, want 0", u.ChatID)
		}
		if u.TradeID != 78995 {
			t.Errorf("TradeID = %d, want 78995", u.TradeID)
		}
		if u.Motto != "A dab a day" {
			t.Errorf("Motto = %q, want %q", u.Motto, "A dab a day")
		}
	})

	t.Run("Multi-user Korupt with Keystone title followed by Habbohagen", func(t *testing.T) {
		pkt := mustDecodeHex(t, "405c4a5041634173444b6f727570740268722d3137302d313036312e68642d3138302d313031342e63682d3233352d313236372e6c672d3237302d313331342e73682d3330302d313331342e68612d313031332d313236372e68652d313630312d312e66612d313230342d312e63612d313831302d31026d02546865204b696e67206f662044656e6d61726b20c2bb204d7c0250455344302e3002025832360249737464026372722e36320250414853464977656c636f6d655f63726577025b636f6c6f723d233333393930305d57656c636f6d6520437265775b2f636f6c6f725d024920025241625e654a486162626f686167656e0268722d3137302d313036312e68642d3138302d313031342e63682d3830392d313331302e6c672d3237302d313233392e73682d3330302d313231342e68612d313031312d313232302e66612d313230342d31026d02c2bb20466f756e646564206279204b6f7275707420c2bb0250455142302e3002024f424430310249737464026372722e3602504148535648484a504148524148")
		users, err := ParseUsers28(pkt[2:])
		if err != nil {
			t.Fatalf("ParseUsers28 error: %v", err)
		}
		if len(users) != 2 {
			t.Fatalf("got %d users, want 2", len(users))
		}
		if users[0].Username != "Korupt" || users[0].ChatID != 4 || users[0].TradeID != 78599 {
			t.Errorf("user[0] = %+v, want Korupt chat=4 trade=78599", users[0])
		}
		if users[1].Username != "Habbohagen" || users[1].ChatID != 6 {
			t.Errorf("user[1] = %+v, want Habbohagen chat=6", users[1])
		}
	})

	t.Run("Empty room packet", func(t *testing.T) {
		pkt := mustDecodeHex(t, "405c484848")
		users, err := ParseUsers28(pkt[2:])
		if err != nil {
			t.Fatalf("ParseUsers28 error: %v", err)
		}
		if len(users) != 0 {
			t.Fatalf("got %d users, want 0", len(users))
		}
	})

	t.Run("Uniclo at ChatID 49 (QL)", func(t *testing.T) {
		pkt := mustDecodeHex(t, "405c49514c60637f4d556e69636c6f0268722d3130352d313036362e68642d3230362d313030312e63682d3233352d313238392e6c672d3237352d313238392e73682d3330302d313234382e68612d313030342d313330392e65612d313430332d313330392e66612d313230382d31333039026d020250415143302e300202424c4e0249737464027374640250414848484849514c48")
		users, err := ParseUsers28(pkt[2:])
		if err != nil {
			t.Fatalf("ParseUsers28 error: %v", err)
		}
		if len(users) != 1 {
			t.Fatalf("got %d users, want 1", len(users))
		}
		if users[0].Username != "Uniclo" || users[0].ChatID != 49 || users[0].TradeID != 229260 {
			t.Errorf("got %+v, want Uniclo chat=49 trade=229260", users[0])
		}
	})

	t.Run("Multi-user untitled first, suffix-titled second, plus pet and bot", func(t *testing.T) {
		vl64 := func(v int) []byte {
			abs := v
			if abs < 0 {
				abs = -abs
			}
			n := 1
			for tmp := abs >> 2; tmp > 0; tmp >>= 6 {
				n++
			}
			b := make([]byte, n)
			b[0] = byte(64 | ((n & 7) << 3) | (abs & 3))
			if v < 0 {
				b[0] |= 4
			}
			for i := 1; i < n; i++ {
				b[i] = byte(64 | ((abs >> (2 + 6*(i-1))) & 0x3f))
			}
			return b
		}
		str02 := func(s string) []byte { return append([]byte(s), 0x02) }

		var pkt []byte
		pkt = append(pkt, vl64(4)...) // 4 entities: human(no title), pet, bot, human(suffix title)

		// Entity 1: human without title (previously broke when not last!)
		pkt = append(pkt, vl64(10)...)
		pkt = append(pkt, vl64(1001)...)
		pkt = append(pkt, str02("Alice")...)
		pkt = append(pkt, str02("hr-100-1")...)
		pkt = append(pkt, str02("f")...)
		pkt = append(pkt, str02("hi")...)
		pkt = append(pkt, vl64(3)...)
		pkt = append(pkt, vl64(4)...)
		pkt = append(pkt, str02("0.0")...)
		pkt = append(pkt, str02("")...)
		pkt = append(pkt, str02("")...)
		pkt = append(pkt, vl64(1)...) // entityType = human
		pkt = append(pkt, str02("std")...)
		pkt = append(pkt, str02("std")...)
		pkt = append(pkt, vl64(4)...)
		pkt = append(pkt, vl64(0)...)
		pkt = append(pkt, vl64(0)...)
		pkt = append(pkt, vl64(0)...) // hasTitle = 0

		// Entity 2: pet (entityType = 2, no infostand/title)
		pkt = append(pkt, vl64(11)...)
		pkt = append(pkt, vl64(2002)...)
		pkt = append(pkt, str02("Fluffy")...)
		pkt = append(pkt, str02("0 0 FFFFFF")...)
		pkt = append(pkt, str02("m")...)
		pkt = append(pkt, str02("")...)
		pkt = append(pkt, vl64(5)...)
		pkt = append(pkt, vl64(5)...)
		pkt = append(pkt, str02("0.0")...)
		pkt = append(pkt, str02("")...)
		pkt = append(pkt, str02("")...)
		pkt = append(pkt, vl64(2)...) // entityType = pet

		// Entity 3: bot (entityType = 3, 1 VL64 interactionID)
		pkt = append(pkt, vl64(12)...)
		pkt = append(pkt, vl64(3003)...)
		pkt = append(pkt, str02("Frank")...)
		pkt = append(pkt, str02("hr-100-2")...)
		pkt = append(pkt, str02("m")...)
		pkt = append(pkt, str02("Welcome")...)
		pkt = append(pkt, vl64(6)...)
		pkt = append(pkt, vl64(6)...)
		pkt = append(pkt, str02("0.0")...)
		pkt = append(pkt, str02("")...)
		pkt = append(pkt, str02("")...)
		pkt = append(pkt, vl64(3)...) // entityType = bot
		pkt = append(pkt, vl64(77)...) // interactionID

		// Entity 4: human with suffix title (hasTitle=1, isPrefix=0, joinText=" ")
		pkt = append(pkt, vl64(13)...)
		pkt = append(pkt, vl64(4004)...)
		pkt = append(pkt, str02("Bob")...)
		pkt = append(pkt, str02("hr-100-3")...)
		pkt = append(pkt, str02("m")...)
		pkt = append(pkt, str02("yo")...)
		pkt = append(pkt, vl64(7)...)
		pkt = append(pkt, vl64(8)...)
		pkt = append(pkt, str02("0.0")...)
		pkt = append(pkt, str02("")...)
		pkt = append(pkt, str02("VIP")...)
		pkt = append(pkt, vl64(1)...) // entityType = human
		pkt = append(pkt, str02("std")...)
		pkt = append(pkt, str02("std")...)
		pkt = append(pkt, vl64(2)...)
		pkt = append(pkt, vl64(0)...)
		pkt = append(pkt, vl64(0)...)
		pkt = append(pkt, vl64(1)...) // hasTitle = 1
		pkt = append(pkt, str02("vip_tag")...)
		pkt = append(pkt, str02("VIP")...)
		pkt = append(pkt, vl64(0)...) // isPrefix = 0 (suffix!)
		pkt = append(pkt, str02(" ")...) // joinText

		// Trailing petLinks=0, clientSurfaces=0
		pkt = append(pkt, vl64(0)...)
		pkt = append(pkt, vl64(0)...)

		users, err := ParseUsers28(pkt)
		if err != nil {
			t.Fatalf("ParseUsers28 error: %v", err)
		}
		if len(users) != 2 {
			t.Fatalf("got %d human users, want 2 (Alice and Bob): %+v", len(users), users)
		}
		if users[0].Username != "Alice" || users[0].ChatID != 10 || users[0].TradeID != 1001 {
			t.Errorf("user[0] = %+v, want Alice chat=10 trade=1001", users[0])
		}
		if users[1].Username != "Bob" || users[1].ChatID != 13 || users[1].TradeID != 4004 {
			t.Errorf("user[1] = %+v, want Bob chat=13 trade=4004", users[1])
		}
	})
}
