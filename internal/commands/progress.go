package commands

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/units"
)

// progressLine renders ONE in-place console line tracking a URL import:
//
//	⠋ 3m12s  ↓ 19,600 files (108.1 MB)  ·  ↑ 96.4/108.1 MB
//
// elapsed · download counters · upload counters, always the same line.
// On a TTY it rewrites in place (\r\x1b[2K — identical styled and
// nostyle, no charm dependency) with a 1s ticker so the clock advances
// between file callbacks; on a non-TTY it prints sparsely (every 5000th
// file / phase flips) so logs stay greppable. ↑ appears once the upload
// phase starts (totals from the preflight estimate when the transport
// measured them exactly; unknown totals render as a bare counter). The
// streaming lane feeds both segments with structured callbacks (emitter
// Progress → fetched, per-batch staged bytes → uploaded).
type progressLine struct {
	w       io.Writer
	isTTY   bool
	mu      sync.Mutex
	start   time.Time
	dnDone  bool  // download segment shown at all
	dnN     int   // files
	dnB     int64 // bytes
	upOn    bool  // upload segment shown
	upB     int64 // uploaded bytes
	upTot   int64 // spool total (0 = unknown)
	active  bool  // a rewritten line is on screen
	lastLog int   // last sparse non-TTY print (files)
	tick    *time.Ticker
	done    chan struct{}
}

func newProgressLine(w io.Writer) *progressLine {
	f, ok := w.(*os.File)
	isTTY := false
	if ok {
		if st, err := f.Stat(); err == nil && st.Mode()&os.ModeCharDevice != 0 {
			isTTY = true
		}
	}
	p := &progressLine{w: w, isTTY: isTTY, start: time.Now(), done: make(chan struct{})}
	if p.isTTY {
		p.tick = time.NewTicker(time.Second)
		go p.loop()
	}
	return p
}

func (p *progressLine) loop() {
	for {
		select {
		case <-p.done:
			return
		case <-p.tick.C:
			p.render()
		}
	}
}

// fetched records download progress (cumulative files/bytes).
func (p *progressLine) fetched(n int, b int64) {
	p.mu.Lock()
	p.dnDone, p.dnN, p.dnB = true, n, b
	sparse := !p.isTTY && (p.lastLog == 0 || n-p.lastLog >= 5000)
	if sparse {
		p.lastLog = n
	}
	p.mu.Unlock()
	if sparse {
		fmt.Fprintf(p.w, "fetched %s files (%s)\n", humanCount(n), units.Format(b))
		return
	}
	p.render()
}

// uploadPhase flips the line to the upload segment (tot = spool bytes, 0
// if unknown).
func (p *progressLine) uploadPhase(tot int64) {
	p.mu.Lock()
	p.upOn, p.upTot = true, tot
	sparse := !p.isTTY
	p.mu.Unlock()
	if sparse {
		fmt.Fprintf(p.w, "uploading (%s)\n", units.Format(tot))
		return
	}
	p.render()
}

// uploaded records cumulative uploaded bytes.
func (p *progressLine) uploaded(b int64) {
	p.mu.Lock()
	p.upB = b
	p.mu.Unlock()
	p.render()
}

// newline clears any active in-place line so following plain output
// starts fresh (without stopping the ticker).
func (p *progressLine) newline() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.isTTY && p.active {
		fmt.Fprint(p.w, "\r\x1b[2K")
		p.active = false
	}
}

// end stops the ticker and clears the line (TTY) so following output
// starts fresh.
func (p *progressLine) end() {
	if p.tick != nil {
		p.tick.Stop()
	}
	close(p.done)
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.isTTY && p.active {
		fmt.Fprint(p.w, "\r\x1b[2K")
		p.active = false
	}
}

func (p *progressLine) render() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.isTTY {
		return
	}
	var b strings.Builder
	b.WriteString("\r\x1b[2K⠋ ")
	b.WriteString(elapsed(p.start))
	if p.dnDone {
		fmt.Fprintf(&b, "  ↓ %s files (%s)", humanCount(p.dnN), units.Format(p.dnB))
	}
	if p.upOn {
		if p.upTot > 0 {
			fmt.Fprintf(&b, "  ·  ↑ %s/%s", units.Format(p.upB), units.Format(p.upTot))
		} else {
			fmt.Fprintf(&b, "  ·  ↑ %s", units.Format(p.upB))
		}
	}
	p.active = true
	fmt.Fprint(p.w, b.String())
}

func elapsed(from time.Time) string {
	d := time.Since(from).Round(time.Second)
	if d < time.Minute {
		return d.String()
	}
	return fmt.Sprintf("%dm%02ds", int(d.Minutes()), int(d.Seconds())%60)
}

// humanCount renders 19600 as 19,600.
func humanCount(n int) string {
	s := fmt.Sprint(n)
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	pre := len(s) % 3
	if pre > 0 {
		b.WriteString(s[:pre])
	}
	for i := pre; i < len(s); i += 3 {
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

// jobProgressLine renders the ref-less server lane's poll loop as ONE
// in-place line (TTY) instead of the prior silence between the enqueue
// print and the terminal outcome — the server fetches, so there is no
// client-side upload segment to meter; the job's own phase + live fetch
// counters (polled from GET .../remote-import/{id}, themselves fed by
// the server's throttled Options.Progress hook) and ingest counts are
// all there is to show:
//
//	⠋ 12s  import: ↓ 1,234/~5,000 files (12.3 MB)
//	⠋ 34s  import: imported 230, deduped 12, quarantined 0   (terminal outcome)
//
// On a non-TTY it logs sparsely — one line per PHASE transition, never
// per poll tick — so CI logs stay readable instead of a line every
// 500ms.
type jobProgressLine struct {
	w       io.Writer
	isTTY   bool
	start   time.Time
	active  bool
	lastLog string // last phase sparse-logged (non-TTY)
}

func newJobProgressLine(w io.Writer) *jobProgressLine {
	f, ok := w.(*os.File)
	isTTY := false
	if ok {
		if st, err := f.Stat(); err == nil && st.Mode()&os.ModeCharDevice != 0 {
			isTTY = true
		}
	}
	return &jobProgressLine{w: w, isTTY: isTTY, start: time.Now()}
}

// update renders the current poll's snapshot. estimateFiles -1 = unknown
// (the preflight estimate did not land yet, or the transport could not
// measure it).
func (p *jobProgressLine) update(phase string, filesFetched, bytesFetched, estimateFiles int64, estimateExact bool, counts map[string]int) {
	if !p.isTTY {
		if phase == p.lastLog {
			return
		}
		p.lastLog = phase
		fmt.Fprintf(p.w, "testorama upload: remote import — %s\n", p.detail(phase, filesFetched, bytesFetched, estimateFiles, estimateExact, counts))
		return
	}
	fmt.Fprint(p.w, "\r\x1b[2K⠋ "+elapsed(p.start)+"  "+p.detail(phase, filesFetched, bytesFetched, estimateFiles, estimateExact, counts))
	p.active = true
}

func (p *jobProgressLine) detail(phase string, filesFetched, bytesFetched, estimateFiles int64, estimateExact bool, counts map[string]int) string {
	switch {
	case filesFetched > 0:
		total := "?"
		if estimateFiles > 0 {
			tilde := "~"
			if estimateExact {
				tilde = ""
			}
			total = tilde + humanCount(int(estimateFiles))
		}
		return fmt.Sprintf("%s: ↓ %s/%s files (%s)", phase, humanCount(int(filesFetched)), total, units.Format(bytesFetched))
	case len(counts) > 0:
		return fmt.Sprintf("%s: imported %d, deduped %d, quarantined %d",
			phase, counts["imported"], counts["deduped"], counts["quarantined"])
	default:
		return phase
	}
}

// end clears the in-place line (TTY only) so following output starts
// fresh.
func (p *jobProgressLine) end() {
	if p.isTTY && p.active {
		// \r\x1b[2K + \n: the clear erases the in-place row, the newline
		// guarantees the terminal lands on a FRESH row — ble.sh and other
		// line editors can misplace the cursor when escape sequences hit
		// a wrapped buffer (the user saw the outcome lines indented by
		// the progress line's leftover column position)
		fmt.Fprint(p.w, "\r\x1b[2K\n")
		p.active = false
	}
}

// dirBytes sums regular-file sizes under root (the spool/upload total).
// pi-lens-ignore: unused
func dirBytes(root string) int64 {
	var total int64
	_ = filepath.WalkDir(root, func(_ string, d os.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if info, ierr := d.Info(); ierr == nil {
				total += info.Size()
			}
		}
		return nil
	})
	return total
}
