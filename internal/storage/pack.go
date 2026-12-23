package storage

// THE PACK FORMAT (openspec add-ingest-batch-packs, design §3): ONE object
// per ingest batch, every file below the pack ceiling a framed member,
// indexed in the DB by pack, hash, offset and frame length and read by ONE
// ranged read of exactly that frame. Format version 1, big-endian:
//
//	6                magic "TPK1\r\n" (the version rides the digit)
//	then per member, in declaration order:
//	4 + 1            frame magic "TPKM"; encoding (1 = a zstd frame, 0 = raw)
//	2 + 8 + 8 + 4    name length n; original size; stored length (the payload
//	                 that follows); the file's registry version
//	32               sha256 of the ORIGINAL bytes
//	n, stored        the name (UTF-8); the payload — its own zstd frame or the
//	                 raw bytes
//
// No trailer: every frame carries its own length, so a whole pack walks to
// EOF without the DB (the rebuild's need) and one member decodes alone (a
// ranged read's need). A frame that decodes to more than its declared size
// fails, a wrong hash fails, and a magic of another format version fails
// loudly as ErrPackVersion — an error, never a miss. Each frame comes from a
// one-goroutine encoder, so a pack's bytes are deterministic for one member
// list: a busy restart rebuilds the same object under the same key.

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/klauspost/compress/zstd"
)

// The magics. The pack's head names the format and its version; the frame's
// head names a member.
var (
	packMagic       = []byte("TPK1\r\n")
	packFrameMagic  = []byte("TPKM")
	packFrameHeader = 4 + 1 + 2 + 8 + 8 + 4 + 32 // the fixed part before the name
)

// PackFormatVersion is the version this build writes and reads.
const PackFormatVersion = 1

// The member encodings, as the index row's `encoding` column spells them.
const (
	PackEncodingZstd = "zstd"
	PackEncodingRaw  = "raw"
)

// packNameMax is sanitizeName's cap on an uploaded file name.
const packNameMax = 512

// packDecoderMaxMemory bounds what ONE frame's decoder may yield: above the
// default batch body (limits.max_body_mb, 100 MiB), far below the library's
// 64 GiB default — a hostile frame cannot make the reader allocate past it.
const packDecoderMaxMemory = 256 << 20

// ErrPackVersion: a magic of another format version (TPK<d>, d ≠ this
// build's). An ERROR for every caller, never a storage miss: the pack is
// whole, only newer than the reader.
var ErrPackVersion = errors.New("storage: pack format version unknown")

// ErrPackFrame: a frame that fails verification — its magic, its declared
// lengths against the bytes read, its size cap, or the sha256 of its
// decoded bytes. The reader maps it to a not-found and flags the pack.
var ErrPackFrame = errors.New("storage: pack frame failed verification")

// PackMember is one file of a pack: what the frame declares and, once
// assembled, where the frame sits in the object (the index row's fields).
type PackMember struct {
	Name     string
	Version  uint32
	Hash     string // sha256 hex of the ORIGINAL bytes
	Size     int64  // the original bytes' length
	Offset   int64  // the frame's first byte in the pack (AssemblePack sets it)
	FrameLen int64  // the whole frame: header plus payload (the one range a reader asks for)
	Encoding string // PackEncodingZstd or PackEncodingRaw
}

// PackInput is one member to encode.
type PackInput struct {
	Name    string
	Version uint32
	Content []byte
}

// PackOptions tunes the member payloads the way the transparent layer
// tunes objects: Compress false stores every member raw (TESTORAMA_ZSTD
// is off); Compress true stores a zstd frame at Level unless the skip-list
// (the builtin signatures plus ExtraSkip) names the media.
type PackOptions struct {
	Compress  bool
	Level     int
	ExtraSkip [][]byte
}

// PackOptionsOf reads the pack's options off the store a writer stands on:
// the transparent layer's settings where one compresses, raw otherwise.
func PackOptionsOf(s Storage) PackOptions {
	if opts, ok := CompressionOf(s); ok {
		return PackOptions{Compress: opts.Enabled, Level: opts.Level, ExtraSkip: opts.extraSkip}
	}
	return PackOptions{}
}

// PackEncoder builds member frames under one set of options. Safe for
// concurrent use: every frame is encoded by ONE goroutine on a pooled
// encoder, so the prepare pool may build a batch's frames in parallel and
// the bytes stay deterministic.
type PackEncoder struct {
	opts    PackOptions
	encPool sync.Pool // *zstd.Encoder
}

// NewPackEncoder validates the options (a level of 0 is the default, 3;
// outside 1..22 is an error, as it is for the transparent layer).
func NewPackEncoder(opts PackOptions) (*PackEncoder, error) {
	if opts.Level == 0 {
		opts.Level = DefaultCompression().Level
	}
	if opts.Level < minZstdLevel || opts.Level > maxZstdLevel {
		return nil, fmt.Errorf("storage: pack zstd level %d outside %d..%d", opts.Level, minZstdLevel, maxZstdLevel)
	}
	e := &PackEncoder{opts: opts}
	if opts.Compress {
		e.encPool.New = func() any {
			enc, err := zstd.NewWriter(nil,
				zstd.WithEncoderLevel(zstd.EncoderLevelFromZstd(opts.Level)),
				zstd.WithEncoderConcurrency(1), // deterministic frames
			)
			if err != nil {
				panic(err) // option error only; construction cannot fail otherwise
			}
			return enc
		}
	}
	return e, nil
}

// EncodeFrame builds ONE member's frame and returns it with the member's
// index fields (Offset stays zero until AssemblePack). The name is the
// uploaded name as sanitizeName accepted it: non-empty, at most 512 bytes,
// valid UTF-8. An empty file is a raw member (a zstd frame of nothing is
// no bytes at all).
func (e *PackEncoder) EncodeFrame(in PackInput) (frame []byte, member PackMember, err error) {
	if in.Name == "" || len(in.Name) > packNameMax || !utf8.ValidString(in.Name) {
		return nil, PackMember{}, fmt.Errorf("storage: pack member name %q is empty, over %d bytes or not UTF-8", in.Name, packNameMax)
	}
	sum := sha256.Sum256(in.Content)
	member = PackMember{
		Name:    in.Name,
		Version: in.Version,
		Hash:    hex.EncodeToString(sum[:]),
		Size:    int64(len(in.Content)),
	}
	head := in.Content
	if len(head) > sniffLen {
		head = head[:sniffLen]
	}
	payload := in.Content
	if e.opts.Compress && len(in.Content) > 0 && !skipListed(head, e.opts.ExtraSkip) {
		enc := e.encPool.Get().(*zstd.Encoder)
		payload = enc.EncodeAll(in.Content, nil)
		e.encPool.Put(enc)
		member.Encoding = PackEncodingZstd
	} else {
		member.Encoding = PackEncodingRaw
	}

	frame = make([]byte, 0, packFrameHeader+len(in.Name)+len(payload))
	frame = append(frame, packFrameMagic...)
	frame = append(frame, byte(encodingCode(member.Encoding)))
	var fixed [54]byte                                           // name length, original size, stored length, version, sha256
	binary.BigEndian.PutUint16(fixed[0:2], uint16(len(in.Name))) //nolint:gosec // G115: the name was refused above packNameMax (512) three lines up: the cast cannot truncate (fix-lint-gosec, R-LG-1)
	binary.BigEndian.PutUint64(fixed[2:10], uint64(member.Size)) //nolint:gosec // G115: Size is len(content): non-negative by construction, and the frame's declared size is unsigned (fix-lint-gosec, R-LG-1)
	binary.BigEndian.PutUint64(fixed[10:18], uint64(len(payload)))
	binary.BigEndian.PutUint32(fixed[18:22], in.Version)
	copy(fixed[22:54], sum[:])
	frame = append(frame, fixed[:]...)
	frame = append(frame, in.Name...)
	frame = append(frame, payload...)
	member.FrameLen = int64(len(frame))
	return frame, member, nil
}

// encodingCode maps the index's spelling to the wire byte.
func encodingCode(encoding string) byte {
	if encoding == PackEncodingZstd {
		return 1
	}
	return 0
}

// AssemblePack lays the magic and the frames in declaration order and
// fills each member's Offset: the pack's bytes for one member list are
// the same whoever assembles them.
func AssemblePack(members []PackMember, frames [][]byte) ([]byte, error) {
	if len(members) != len(frames) {
		return nil, fmt.Errorf("storage: pack assembly: %d members, %d frames", len(members), len(frames))
	}
	if len(members) == 0 {
		return nil, nil // nothing to store: no pack, no bytes
	}
	total := len(packMagic)
	for _, f := range frames {
		total += len(f)
	}
	pack := make([]byte, 0, total)
	pack = append(pack, packMagic...)
	off := int64(len(packMagic))
	for i, f := range frames {
		if int64(len(f)) != members[i].FrameLen {
			return nil, fmt.Errorf("storage: pack assembly: member %q frame is %d bytes, its index says %d", members[i].Name, len(f), members[i].FrameLen)
		}
		members[i].Offset = off
		pack = append(pack, f...)
		off += int64(len(f))
	}
	return pack, nil
}

// EncodePack encodes and assembles in one call (serially: the tests and
// the standalone legs; the batch writer encodes on its prepare pool and
// assembles once). Members must already be distinct by hash; the caller
// dedupes.
func EncodePack(inputs []PackInput, opts PackOptions) (pack []byte, members []PackMember, err error) {
	e, err := NewPackEncoder(opts)
	if err != nil {
		return nil, nil, err
	}
	frames := make([][]byte, len(inputs))
	members = make([]PackMember, len(inputs))
	for i, in := range inputs {
		frames[i], members[i], err = e.EncodeFrame(in)
		if err != nil {
			return nil, nil, err
		}
	}
	pack, err = AssemblePack(members, frames)
	if err != nil {
		return nil, nil, err
	}
	return pack, members, nil
}

// packFrameHead is a parsed frame header.
type packFrameHead struct {
	encoding byte
	nameLen  int
	size     int64
	stored   int64
	version  uint32
	hash     [32]byte
}

// parseFrameHead reads the fixed header of a frame that is at least
// packFrameHeader bytes; the caller checks the rest against the bytes read.
func parseFrameHead(frame []byte) (packFrameHead, error) {
	var h packFrameHead
	if len(frame) < packFrameHeader || string(frame[:4]) != string(packFrameMagic) {
		return h, fmt.Errorf("%w: frame magic %q, want %q", ErrPackFrame, frame[:min(4, len(frame))], packFrameMagic)
	}
	h.encoding = frame[4]
	if h.encoding > 1 {
		return h, fmt.Errorf("%w: encoding %d", ErrPackFrame, h.encoding)
	}
	h.nameLen = int(binary.BigEndian.Uint16(frame[5:7]))
	// A frame's declared sizes are unsigned; one above MaxInt64 wraps
	// negative here, and DecodeFrame refuses every negative size before
	// it is used: the cast cannot let a hostile length through.
	h.size = int64(binary.BigEndian.Uint64(frame[7:15]))    //nolint:gosec // G115: refused below when negative (a wrapped value); the check is the bound (fix-lint-gosec, R-LG-1)
	h.stored = int64(binary.BigEndian.Uint64(frame[15:23])) //nolint:gosec // G115: the same bound as size: refused below when negative (fix-lint-gosec, R-LG-1)
	h.version = binary.BigEndian.Uint32(frame[23:27])
	copy(h.hash[:], frame[27:59])
	return h, nil
}

// packDecoders pools the frame decoders (stateless DecodeAll; bounded memory).
var packDecoders sync.Pool // *zstd.Decoder

func packDecoder() *zstd.Decoder {
	if d, ok := packDecoders.Get().(*zstd.Decoder); ok {
		return d
	}
	d, err := zstd.NewReader(nil,
		zstd.WithDecoderConcurrency(1),
		zstd.WithDecoderLowmem(true),
		zstd.WithDecoderMaxMemory(packDecoderMaxMemory),
	)
	if err != nil {
		panic(err) // option error only; construction cannot fail otherwise
	}
	return d
}

// DecodeFrame verifies and decodes ONE member's frame — exactly the bytes
// of [Offset, Offset+FrameLen), as the ranged read returned them — and
// answers the member's fields with the ORIGINAL bytes. Verified before
// any byte is answered: the frame magic; the declared lengths against the
// bytes read (the frame is header, name and payload, to the byte); the
// declared size against the payload (raw: the stored length equals it;
// zstd: the decode yields EXACTLY it — a frame that yields more, or
// fewer, fails before the hash is consulted); and the sha256 of the
// decoded bytes against wantHash (the ref's or the index row's hash). A
// verification failure is ErrPackFrame.
func DecodeFrame(frame []byte, wantHash string) (PackMember, []byte, error) {
	h, err := parseFrameHead(frame)
	if err != nil {
		return PackMember{}, nil, err
	}
	if h.nameLen == 0 || h.nameLen > packNameMax {
		return PackMember{}, nil, fmt.Errorf("%w: name length %d", ErrPackFrame, h.nameLen)
	}
	end := int64(packFrameHeader) + int64(h.nameLen) + h.stored
	if h.size < 0 || h.stored < 0 || end != int64(len(frame)) {
		return PackMember{}, nil, fmt.Errorf("%w: declared length %d (header %d + name %d + payload %d) against %d bytes read",
			ErrPackFrame, end, packFrameHeader, h.nameLen, h.stored, len(frame))
	}
	name := string(frame[packFrameHeader : packFrameHeader+h.nameLen])
	payload := frame[packFrameHeader+h.nameLen:]
	encoding := PackEncodingRaw
	var content []byte
	if h.encoding == 1 {
		encoding = PackEncodingZstd
		decoded, derr := packDecoder().DecodeAll(payload, nil)
		if derr != nil {
			return PackMember{}, nil, fmt.Errorf("%w: payload does not decode: %w", ErrPackFrame, derr)
		}
		// THE SIZE CAP: the decode may yield EXACTLY the declared size — one
		// byte more is a frame that lies about its content (a zstd frame can
		// expand a thousandfold), and one byte less a truncated one; the
		// declared size is what bounds the reader before the hash is consulted.
		if int64(len(decoded)) != h.size {
			return PackMember{}, nil, fmt.Errorf("%w: payload yields %d bytes, the frame declares %d", ErrPackFrame, len(decoded), h.size)
		}
		content = decoded
	} else {
		if h.stored != h.size {
			return PackMember{}, nil, fmt.Errorf("%w: raw payload of %d bytes for a declared size of %d", ErrPackFrame, h.stored, h.size)
		}
		content = payload
	}
	if got := sha256.Sum256(content); wantHash == "" || hex.EncodeToString(got[:]) != wantHash {
		return PackMember{}, nil, fmt.Errorf("%w: decoded bytes hash to a different content than %s", ErrPackFrame, shortHash(wantHash))
	}
	if !utf8.ValidString(name) {
		return PackMember{}, nil, fmt.Errorf("%w: name is not UTF-8", ErrPackFrame)
	}
	return PackMember{
		Name:     name,
		Version:  h.version,
		Hash:     wantHash,
		Size:     h.size,
		FrameLen: int64(len(frame)),
		Encoding: encoding,
	}, content, nil
}

// shortHash names a hash briefly in errors (the ULID display law's
// spirit: the tail tells two ids apart).
func shortHash(h string) string {
	if len(h) > 12 {
		return "…" + h[len(h)-12:]
	}
	return h
}

// PackHeadVersion reads the format version off a pack's first bytes (at
// least 4: "TPK" and the digit). Another version is ErrPackVersion; a
// head that is no pack at all is ErrPackFrame.
func PackHeadVersion(head []byte) (int, error) {
	if len(head) < 4 || string(head[:3]) != "TPK" {
		return 0, fmt.Errorf("%w: head %q is no pack", ErrPackFrame, head)
	}
	if head[3] == '0'+PackFormatVersion {
		return PackFormatVersion, nil
	}
	if head[3] >= '0' && head[3] <= '9' {
		return int(head[3] - '0'), fmt.Errorf("%w: TPK%c, this build reads TPK%d", ErrPackVersion, head[3], PackFormatVersion)
	}
	return 0, fmt.Errorf("%w: head %q is no pack", ErrPackFrame, head)
}

// WalkPack walks a whole pack to EOF without the DB, calling fn for every
// member with its frame's place in the object and its ORIGINAL bytes,
// each verified against its own frame's hash. The head's magic names the
// format and its version: another version answers ErrPackVersion before
// any frame is read; a trailing partial frame or an empty pack (a magic
// and nothing after it) fails as a frame.
func WalkPack(pack []byte, fn func(m PackMember, content []byte) error) error {
	if _, err := PackHeadVersion(pack); err != nil {
		return err
	}
	if len(pack) < len(packMagic) || string(pack[:len(packMagic)]) != string(packMagic) {
		return fmt.Errorf("%w: head %q, want %q", ErrPackFrame, pack[:min(len(pack), 6)], packMagic)
	}
	pos := int64(len(packMagic))
	n := 0
	for pos < int64(len(pack)) {
		if int64(len(pack))-pos < int64(packFrameHeader) {
			return fmt.Errorf("%w: %d trailing bytes at offset %d are no frame", ErrPackFrame, int64(len(pack))-pos, pos)
		}
		h, err := parseFrameHead(pack[pos:])
		if err != nil {
			return fmt.Errorf("at offset %d: %w", pos, err)
		}
		end := pos + int64(packFrameHeader) + int64(h.nameLen) + h.stored
		if end > int64(len(pack)) || end <= pos {
			return fmt.Errorf("at offset %d: %w: frame of %d bytes runs past the object's %d", pos, ErrPackFrame, end-pos, len(pack))
		}
		m, content, err := DecodeFrame(pack[pos:end], hex.EncodeToString(h.hash[:]))
		if err != nil {
			return fmt.Errorf("at offset %d: %w", pos, err)
		}
		m.Offset = pos
		if err := fn(m, content); err != nil {
			return err
		}
		pos = end
		n++
	}
	if n == 0 {
		return fmt.Errorf("%w: a pack with no member", ErrPackFrame)
	}
	return nil
}

// THE PACK REFS (design §3). A registry row, an attachments row or a
// run-artifacts row names one of a pack's members by a REF: the pack's
// key, then the member's hash — seven segments. Strict like a blob key's
// shape, and for its reason: a ref carries no offset, is servable under
// /files/, and CANNOT BE FORGED BY AN UPLOADED FILE NAME — a raw key is
// p/{project}/l/{run}/raw/{name} and its fifth segment is fixed to raw or
// quarantine by the key laws, so no name puts packs there; the seventh
// segment must be 64 lowercase hex and the sixth an ingest batch id (32
// hex) under the .tpk extension. A raw key whose NAME contains "packs/"
// has more than seven segments and is refused by the count alone.

const (
	packsSegment = "packs"
	packExt      = ".tpk"
)

// PacksPrefix is a run's pack prefix, without the trailing slash (the
// sweep lists it; the manual delete reads it).
func PacksPrefix(projectID, testRunID string) string {
	return "p/" + projectID + "/l/" + testRunID + "/" + packsSegment
}

// PackKey builds one ingest batch's pack object key.
func PackKey(projectID, testRunID, batchID string) string {
	return PacksPrefix(projectID, testRunID) + "/" + batchID + packExt
}

// PackRef builds a member's ref: the pack's key, then the sha256 hex of
// the member's ORIGINAL bytes.
func PackRef(packKey, hash string) string { return packKey + "/" + hash }

// PackRefParts parses a pack ref into its pack's key and the member's
// hash; ok=false for every other shape (a blob key, a raw key, a ref with
// an extra segment, a batch id of another shape, a hash of another case).
func PackRefParts(ref string) (packKey, hash string, ok bool) {
	segs := strings.Split(ref, "/")
	if len(segs) != 7 || segs[0] != "p" || segs[1] == "" || segs[2] != "l" || segs[3] == "" || segs[4] != packsSegment {
		return "", "", false
	}
	id, hasExt := strings.CutSuffix(segs[5], packExt)
	if !hasExt || len(id) != 32 || !isLowerHex(id) || len(segs[6]) != 64 || !isLowerHex(segs[6]) {
		return "", "", false
	}
	return strings.Join(segs[:6], "/"), segs[6], true
}

// IsPackRef reports whether a storage ref names a pack member.
func IsPackRef(ref string) bool {
	_, _, ok := PackRefParts(ref)
	return ok
}

// IsPackKey reports whether a storage key is a pack object's own key —
// p/{project}/l/{run}/packs/{batch id}.tpk, six segments (a member's ref
// has a seventh). The manual delete and the sweep read it off a listing.
func IsPackKey(key string) bool {
	segs := strings.Split(key, "/")
	if len(segs) != 6 || segs[0] != "p" || segs[1] == "" || segs[2] != "l" || segs[3] == "" || segs[4] != packsSegment {
		return false
	}
	id, hasExt := strings.CutSuffix(segs[5], packExt)
	return hasExt && len(id) == 32 && isLowerHex(id)
}
