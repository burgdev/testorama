package storage

// The pack format's pin (openspec add-ingest-batch-packs, design §9): P2 —
// the frame encodes and decodes round-trip for zstd, raw and skip-list
// media; an over-yielding frame (M2 removes the size cap), a bad magic and
// a wrong hash (M3 skips the hash check) fail; a whole pack walks to EOF
// without the DB; a magic of another version is ErrPackVersion; and a
// pack's bytes are deterministic for one member list.

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"
)

// p2Inputs is one member list covering the three encodings: a compressible
// result JSON (zstd), a PNG (the skip-list: raw), and a tiny text.
func p2Inputs() []PackInput {
	return []PackInput{
		{Name: "01-result.json", Version: 1, Content: bytes.Repeat([]byte(`{"name":"login","status":"passed","steps":[1,2,3]}`), 64)},
		{Name: "attachments/screenshot.png", Version: 1, Content: append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'}, testContent(2048, 'g')...)},
		{Name: "environment.properties", Version: 3, Content: []byte("os=linux\nbrowser=chromium\n")},
	}
}

func encodingOf(members []PackMember, name string) string {
	for _, m := range members {
		if m.Name == name {
			return m.Encoding
		}
	}
	return ""
}

// TestP2PackFrameRoundTrip: encode, decode, equal — under compression the
// JSON is a zstd frame and the PNG raw (the skip-list), with compression
// off every member raw; each frame decodes ALONE to the original bytes
// with the index fields intact.
func TestP2PackFrameRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name      string
		opts      PackOptions
		json, png string
	}{
		{"compressed", PackOptions{Compress: true, Level: 3}, PackEncodingZstd, PackEncodingRaw},
		{"compression off", PackOptions{}, PackEncodingRaw, PackEncodingRaw},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pack, members, err := EncodePack(p2Inputs(), tc.opts)
			if err != nil {
				t.Fatalf("encode: %v", err)
			}
			if got := encodingOf(members, "01-result.json"); got != tc.json {
				t.Errorf("the JSON member's encoding = %q, want %q", got, tc.json)
			}
			if got := encodingOf(members, "attachments/screenshot.png"); got != tc.png {
				t.Errorf("the PNG member's encoding = %q, want %q (the skip-list)", got, tc.png)
			}
			if !bytes.HasPrefix(pack, packMagic) {
				t.Fatalf("the pack does not start with %q", packMagic)
			}
			if members[0].Offset != int64(len(packMagic)) {
				t.Errorf("the first member's offset = %d, want %d (right after the magic)", members[0].Offset, len(packMagic))
			}
			for i, in := range p2Inputs() {
				m := members[i]
				if m.Hash != hashOfB(in.Content) || m.Size != int64(len(in.Content)) || m.Version != in.Version {
					t.Fatalf("member %s: hash %s size %d version %d, want %s %d %d", m.Name, m.Hash, m.Size, m.Version, hashOfB(in.Content), len(in.Content), in.Version)
				}
				if i > 0 && m.Offset != members[i-1].Offset+members[i-1].FrameLen {
					t.Fatalf("member %s's offset %d does not follow member %s's frame (ends at %d)", m.Name, m.Offset, members[i-1].Name, members[i-1].Offset+members[i-1].FrameLen)
				}
				// One member decodes ALONE: exactly its frame's bytes.
				frame := pack[m.Offset : m.Offset+m.FrameLen]
				if !bytes.HasPrefix(frame, packFrameMagic) {
					t.Fatalf("member %s's frame does not start with %q", m.Name, packFrameMagic)
				}
				got, content, err := DecodeFrame(frame, m.Hash)
				if err != nil {
					t.Fatalf("decode %s alone: %v", m.Name, err)
				}
				if !bytes.Equal(content, in.Content) {
					t.Errorf("member %s: decoded %d bytes, want the original %d", m.Name, len(content), len(in.Content))
				}
				if got.Name != m.Name || got.Version != m.Version || got.Size != m.Size || got.FrameLen != m.FrameLen || got.Encoding != m.Encoding {
					t.Errorf("member %s: decoded index fields %+v, want %+v", m.Name, got, m)
				}
				// The index's whole length IS the frame: the next byte belongs
				// to the next member (or the object ends).
				if i == len(members)-1 && m.Offset+m.FrameLen != int64(len(pack)) {
					t.Errorf("the last frame ends at %d, the pack is %d bytes", m.Offset+m.FrameLen, len(pack))
				}
			}
			if tc.json == PackEncodingZstd && members[0].FrameLen >= members[0].Size {
				t.Errorf("the compressible JSON member's frame (%d bytes) should be smaller than its content (%d bytes)", members[0].FrameLen, members[0].Size)
			}
		})
	}
}

// handFrame builds a frame byte by byte, bypassing the encoder: the
// failure pins need frames that lie.
func handFrame(encoding byte, name string, version uint32, size uint64, payload []byte, hash [32]byte) []byte {
	f := make([]byte, 0, packFrameHeader+len(name)+len(payload))
	f = append(f, packFrameMagic...)
	f = append(f, encoding)
	var fixed [54]byte
	binary.BigEndian.PutUint16(fixed[0:2], uint16(len(name))) //nolint:gosec // G115: the test's member names are a few bytes, far under the 512 the format caps (fix-lint-gosec, R-LG-1)
	binary.BigEndian.PutUint64(fixed[2:10], size)
	binary.BigEndian.PutUint64(fixed[10:18], uint64(len(payload)))
	binary.BigEndian.PutUint32(fixed[18:22], version)
	copy(fixed[22:], hash[:])
	f = append(f, fixed[:]...)
	f = append(f, name...)
	f = append(f, payload...)
	return f
}

// TestP2PackFrameFailures: the four ways a frame lies. An over-yielding
// frame declares ten bytes, carries twenty and hashes the twenty — only
// the size cap refuses it (M2: the cap removed, the hash agrees and the
// frame passes); a wrong hash carries honest lengths and other bytes
// (M3: the hash check skipped, the frame passes); a bad magic and a
// length that does not match the bytes read fail before either.
func TestP2PackFrameFailures(t *testing.T) {
	// An over-yielding frame: declared size 10, payload twenty bytes, the
	// declared hash OF THE TWENTY so that the hash check alone would pass.
	twenty := testContent(20, 'o')
	zTwenty := zstdBytes(t, twenty)
	h := sha256.Sum256(twenty)
	over := handFrame(1, "over.json", 1, 10, zTwenty, h)
	_, _, err := DecodeFrame(over, hashOfB(twenty))
	if !errors.Is(err, ErrPackFrame) || !strings.Contains(err.Error(), "yields 20 bytes") {
		t.Fatalf("an over-yielding frame = %v, want ErrPackFrame naming the 20 yielded bytes against 10 declared (M2)", err)
	}
	// The same frame with an honest size decodes (the pin's witness that
	// only the cap refuses it).
	honest := handFrame(1, "over.json", 1, 20, zTwenty, h)
	if _, got, err := DecodeFrame(honest, hashOfB(twenty)); err != nil || !bytes.Equal(got, twenty) {
		t.Fatalf("the honest frame = %v equal=%v, want it to decode", err, bytes.Equal(got, twenty))
	}

	// A wrong hash: raw, honest lengths, the declared hash of OTHER bytes.
	other := testContent(16, 'x')
	_, _, err = DecodeFrame(handFrame(0, "other.bin", 2, 16, other, sha256.Sum256(testContent(16, 'y'))), hashOfB(testContent(16, 'y')))
	if !errors.Is(err, ErrPackFrame) || !strings.Contains(err.Error(), "hash") {
		t.Fatalf("a wrong hash = %v, want ErrPackFrame naming the hash (M3)", err)
	}
	// The hash the caller carries is the one checked: the honest hash of
	// OTHER bytes against a frame that declares its own correct hash fails too.
	good := handFrame(0, "other.bin", 2, 16, other, sha256.Sum256(other))
	if _, _, err := DecodeFrame(good, hashOfB(testContent(16, 'y'))); !errors.Is(err, ErrPackFrame) {
		t.Fatalf("a frame verified against a foreign hash = %v, want ErrPackFrame", err)
	}
	if _, _, err := DecodeFrame(good, ""); !errors.Is(err, ErrPackFrame) {
		t.Fatalf("a frame verified against an empty hash = %v, want ErrPackFrame", err)
	}

	// A bad magic.
	bad := append([]byte(nil), good...)
	copy(bad[:4], "TPKX")
	if _, _, err := DecodeFrame(bad, hashOfB(other)); !errors.Is(err, ErrPackFrame) {
		t.Fatalf("a bad frame magic = %v, want ErrPackFrame", err)
	}
	// Declared lengths against the bytes read: one byte short, one byte long.
	if _, _, err := DecodeFrame(good[:len(good)-1], hashOfB(other)); !errors.Is(err, ErrPackFrame) {
		t.Fatalf("a frame one byte short = %v, want ErrPackFrame", err)
	}
	if _, _, err := DecodeFrame(append(good, 0), hashOfB(other)); !errors.Is(err, ErrPackFrame) {
		t.Fatalf("a frame one byte long = %v, want ErrPackFrame", err)
	}
	// A raw frame whose stored length is not its size.
	if _, _, err := DecodeFrame(handFrame(0, "lie.bin", 1, 15, other, sha256.Sum256(other)), hashOfB(other)); !errors.Is(err, ErrPackFrame) {
		t.Fatalf("a raw frame with stored != size = %v, want ErrPackFrame", err)
	}
	// A zstd frame that decodes to FEWER bytes than declared.
	if _, _, err := DecodeFrame(handFrame(1, "short.json", 1, 21, zTwenty, h), hashOfB(twenty)); !errors.Is(err, ErrPackFrame) {
		t.Fatalf("a frame yielding fewer than declared = %v, want ErrPackFrame", err)
	}
	// A payload that is no zstd frame at all.
	junk := handFrame(1, "junk.json", 1, 4, []byte("not-zstd-at-all"), sha256.Sum256([]byte("abcd")))
	if _, _, err := DecodeFrame(junk, hashOfB([]byte("abcd"))); !errors.Is(err, ErrPackFrame) {
		t.Fatalf("a payload that does not decode = %v, want ErrPackFrame", err)
	}
	// A frame shorter than its fixed header, and an unknown encoding code.
	if _, _, err := DecodeFrame(good[:30], hashOfB(other)); !errors.Is(err, ErrPackFrame) {
		t.Fatalf("a truncated header = %v, want ErrPackFrame", err)
	}
	if _, _, err := DecodeFrame(handFrame(7, "enc.bin", 1, 16, other, sha256.Sum256(other)), hashOfB(other)); !errors.Is(err, ErrPackFrame) {
		t.Fatalf("an unknown encoding = %v, want ErrPackFrame", err)
	}
}

// TestP2PackWalksToEOFWithoutTheDB: a pack read whole with no database
// recovers every member's name, version and bytes, each hashing to its
// frame's hash, at the offsets the encoder recorded; a truncated pack, a
// trailing partial frame and an empty pack fail loudly; a magic of
// another format version is ErrPackVersion — an error, never a miss —
// and no-pack bytes are ErrPackFrame.
func TestP2PackWalksToEOFWithoutTheDB(t *testing.T) {
	inputs := p2Inputs()
	pack, members, err := EncodePack(inputs, PackOptions{Compress: true, Level: 3})
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	var walked []PackMember
	err = WalkPack(pack, func(m PackMember, content []byte) error {
		i := len(walked)
		if !bytes.Equal(content, inputs[i].Content) {
			t.Errorf("walk: member %s decoded %d bytes, want the original %d", m.Name, len(content), len(inputs[i].Content))
		}
		if m != members[i] {
			t.Errorf("walk: member %+v, want the encoder's %+v", m, members[i])
		}
		walked = append(walked, m)
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	if len(walked) != len(inputs) {
		t.Fatalf("walk recovered %d members, want %d", len(walked), len(inputs))
	}

	// Failures: each one is an error that names its cause.
	for name, tc := range map[string]struct {
		pack []byte
		want error
	}{
		"truncated payload":  {pack[:len(pack)-5], ErrPackFrame},
		"trailing partial":   {append(append([]byte(nil), pack...), 1, 2, 3), ErrPackFrame},
		"magic alone":        {append([]byte(nil), packMagic...), ErrPackFrame},
		"not a pack":         {[]byte("NOTA PACK AT ALL, JUST BYTES AND MORE"), ErrPackFrame},
		"empty":              {nil, ErrPackFrame},
		"another version":    {append([]byte("TPK2\r\n"), pack[6:]...), ErrPackVersion},
		"yet another":        {append([]byte("TPK9\r\n"), pack[6:]...), ErrPackVersion},
		"bad magic line end": {append([]byte("TPK1XX"), pack[6:]...), ErrPackFrame},
	} {
		if err := WalkPack(tc.pack, func(PackMember, []byte) error { return nil }); !errors.Is(err, tc.want) {
			t.Errorf("%s: WalkPack = %v, want %v", name, err, tc.want)
		}
	}
	if v, err := PackHeadVersion(pack); err != nil || v != PackFormatVersion {
		t.Fatalf("PackHeadVersion = %d %v, want %d nil", v, err, PackFormatVersion)
	}
	// The version error is not a miss, and carries no ErrNotFound.
	_, err = PackHeadVersion([]byte("TPK2\r\n"))
	if !errors.Is(err, ErrPackVersion) || errors.Is(err, ErrNotFound) {
		t.Fatalf("another version = %v, want ErrPackVersion and never ErrNotFound", err)
	}
	// A frame that fails inside the walk names its offset.
	tampered := append([]byte(nil), pack...)
	// The PNG member is raw: flip a byte of its content inside its frame.
	png := members[1]
	tampered[png.Offset+int64(packFrameHeader)+int64(len(png.Name))] ^= 0xFF
	err = WalkPack(tampered, func(PackMember, []byte) error { return nil })
	if !errors.Is(err, ErrPackFrame) || !strings.Contains(err.Error(), "at offset") {
		t.Fatalf("a tampered member inside a walk = %v, want ErrPackFrame at its offset", err)
	}
	// fn's own error stops the walk unchanged.
	stop := errors.New("stop")
	if err := WalkPack(pack, func(PackMember, []byte) error { return stop }); !errors.Is(err, stop) {
		t.Fatalf("the walk's callback error = %v, want it unchanged", err)
	}
}

// TestP2PackDeterministic: the same member list gives the same bytes from
// two encoders, and from frames built concurrently on a pool of encoders
// (the prepare pool's shape) — a busy restart rebuilds the same object.
func TestP2PackDeterministic(t *testing.T) {
	inputs := p2Inputs()
	a, ma, err := EncodePack(inputs, PackOptions{Compress: true, Level: 3})
	if err != nil {
		t.Fatal(err)
	}
	b, mb, err := EncodePack(inputs, PackOptions{Compress: true, Level: 3})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) || !reflect.DeepEqual(ma, mb) {
		t.Fatal("two encoders produced different bytes or index rows for one member list")
	}
	// Concurrently, one frame per goroutine.
	e, err := NewPackEncoder(PackOptions{Compress: true, Level: 3})
	if err != nil {
		t.Fatal(err)
	}
	frames := make([][]byte, len(inputs))
	parallel := make([]PackMember, len(inputs))
	errs := make([]error, len(inputs))
	var wg sync.WaitGroup
	for i := range inputs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			frames[i], parallel[i], errs[i] = e.EncodeFrame(inputs[i])
		}(i)
	}
	wg.Wait()
	for _, e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	c, err := AssemblePack(parallel, frames)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, c) || !reflect.DeepEqual(ma, parallel) {
		t.Fatal("frames built concurrently differ from the serial pack, or their index rows do")
	}
	// Another member list, or another order, is another object.
	if d, _, _ := EncodePack([]PackInput{inputs[1], inputs[0], inputs[2]}, PackOptions{Compress: true, Level: 3}); bytes.Equal(a, d) {
		t.Fatal("a re-ordered member list produced the same bytes")
	}
	// Options: a level outside 1..22 is refused; 0 is the default.
	if _, err := NewPackEncoder(PackOptions{Compress: true, Level: 23}); err == nil {
		t.Fatal("level 23 accepted")
	}
	if e, err := NewPackEncoder(PackOptions{Compress: true}); err != nil || e.opts.Level != DefaultCompression().Level {
		t.Fatalf("level 0 = %d %v, want the default %d", e.opts.Level, err, DefaultCompression().Level)
	}
	// An empty member list is no pack at all.
	if p, m, err := EncodePack(nil, PackOptions{}); err != nil || p != nil || len(m) != 0 {
		t.Fatalf("an empty member list = %d bytes, %d members, %v; want none", len(p), len(m), err)
	}
	// An empty file is a raw member that round-trips.
	e2, _ := NewPackEncoder(PackOptions{Compress: true})
	f, m, err := e2.EncodeFrame(PackInput{Name: "empty.txt", Version: 1})
	if err != nil || m.Encoding != PackEncodingRaw || m.Size != 0 {
		t.Fatalf("an empty member = %+v %v, want a raw member of size 0", m, err)
	}
	if got, content, err := DecodeFrame(f, m.Hash); err != nil || len(content) != 0 || got.Name != "empty.txt" {
		t.Fatalf("the empty member decodes to %d bytes, %v", len(content), err)
	}
	// The name law: empty, over 512 bytes, or not UTF-8 is refused.
	for _, name := range []string{"", strings.Repeat("n", 513), "bad\xffutf8"} {
		if _, _, err := e2.EncodeFrame(PackInput{Name: name, Version: 1}); err == nil {
			t.Errorf("name %q accepted", name)
		}
	}
}

// TestP2PackOptionsOf: the writer's options come off the store — the
// transparent layer's settings where one compresses, raw where none does,
// and raw through a view the resolver cannot see behind.
func TestP2PackOptionsOf(t *testing.T) {
	c, inner, _ := newCompressedFS(t)
	if o := PackOptionsOf(c); !o.Compress || o.Level != DefaultCompression().Level || len(o.ExtraSkip) != 0 {
		t.Fatalf("PackOptionsOf(Compressed) = %+v, want compression at the layer's level", o)
	}
	if o := PackOptionsOf(inner); o.Compress {
		t.Fatalf("PackOptionsOf(FS) = %+v, want raw", o)
	}
	if o := PackOptionsOf(plainView{c}); o.Compress {
		t.Fatalf("PackOptionsOf(a plain view of the layer) = %+v, want raw: no Unwrap, nothing to see", o)
	}
	opts := DefaultCompression()
	opts.extraSkip = [][]byte{[]byte("MKV\xA1")}
	c2, err := NewCompressed(inner, opts)
	if err != nil {
		t.Fatal(err)
	}
	if o := PackOptionsOf(c2); len(o.ExtraSkip) != 1 {
		t.Fatalf("PackOptionsOf carries %d extra skip entries, want the layer's 1", len(o.ExtraSkip))
	}
}

// zstdBytes zstd-encodes content for a hand-built frame.
func zstdBytes(t *testing.T, content []byte) []byte {
	t.Helper()
	e, err := NewPackEncoder(PackOptions{Compress: true, Level: 3})
	if err != nil {
		t.Fatal(err)
	}
	frame, _, err := e.EncodeFrame(PackInput{Name: "x", Version: 1, Content: content})
	if err != nil {
		t.Fatal(err)
	}
	return frame[packFrameHeader+1:]
}
