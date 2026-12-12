package intro

import (
	"encoding/binary"
	"fmt"
	"strings"
)

// SID is a PSID tune.
type SID struct {
	Title, Author, Released string
	Load, Init, Play        int
	Songs, StartSong        int
	Data                    []byte
	NTSC                    bool
}

// ParseSID reads a .sid file. Only PSID tunes that are called once per frame (1x speed, raster timing) are
// accepted: RSID tunes, tunes timed by a CIA timer and tunes without a play address are refused.
func ParseSID(b []byte) (*SID, error) {
	if len(b) < 0x76 {
		return nil, fmt.Errorf("not a SID file (too short)")
	}
	magic := string(b[:4])
	if magic == "RSID" {
		return nil, fmt.Errorf("RSID tunes need a real C64 environment and are not supported")
	}
	if magic != "PSID" {
		return nil, fmt.Errorf("not a SID file")
	}
	be := binary.BigEndian
	ver := int(be.Uint16(b[4:]))
	off := int(be.Uint16(b[6:]))
	s := &SID{
		Load:      int(be.Uint16(b[8:])),
		Init:      int(be.Uint16(b[10:])),
		Play:      int(be.Uint16(b[12:])),
		Songs:     int(be.Uint16(b[14:])),
		StartSong: int(be.Uint16(b[16:])),
		Title:     cstr(b[0x16:0x36]),
		Author:    cstr(b[0x36:0x56]),
		Released:  cstr(b[0x56:0x76]),
	}
	speed := be.Uint32(b[18:])
	if off > len(b) {
		return nil, fmt.Errorf("broken SID file")
	}
	data := b[off:]
	if s.Load == 0 {
		if len(data) < 2 {
			return nil, fmt.Errorf("broken SID file")
		}
		s.Load = int(data[0]) | int(data[1])<<8
		data = data[2:]
	}
	s.Data = append([]byte(nil), data...)
	if ver >= 2 && len(b) >= 0x78 {
		flags := be.Uint16(b[0x76:])
		if flags&0x02 != 0 {
			return nil, fmt.Errorf("this tune needs the PlaySID environment and is not supported")
		}
		s.NTSC = (flags>>2)&3 == 2
	}
	if s.Play == 0 {
		return nil, fmt.Errorf("the tune installs its own interrupt (no play address) – only 1x speed tunes with a play address are supported")
	}
	if s.Init == 0 {
		s.Init = s.Load
	}
	if s.Songs < 1 {
		s.Songs = 1
	}
	if s.StartSong < 1 || s.StartSong > s.Songs {
		s.StartSong = 1
	}
	// speed bit per song (bit 0 = song 1): 1 = CIA timer (usually not 1x speed)
	if speed != 0 {
		var cia []string
		for i := 0; i < min(s.Songs, 32); i++ {
			if speed&(1<<i) != 0 {
				cia = append(cia, fmt.Sprint(i+1))
			}
		}
		if len(cia) == s.Songs || len(cia) == 32 {
			return nil, fmt.Errorf("the tune is timed by a CIA timer, not once per frame – only 1x speed is supported")
		}
	}
	if s.Load+len(s.Data) > 0x10000 {
		return nil, fmt.Errorf("broken SID file (data beyond $FFFF)")
	}
	return s, nil
}

// SongUsesCIA reports whether song (0-based) is marked as CIA timed.
func (s *SID) SongUsesCIA(raw []byte, song int) bool {
	if len(raw) < 0x16 || song >= 32 {
		return false
	}
	return binary.BigEndian.Uint32(raw[18:])&(1<<song) != 0
}

func cstr(b []byte) string {
	if i := strings.IndexByte(string(b), 0); i >= 0 {
		b = b[:i]
	}
	var sb strings.Builder
	for _, c := range b {
		// Latin-1
		sb.WriteRune(rune(c))
	}
	return strings.TrimSpace(sb.String())
}
