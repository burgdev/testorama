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
	w            io.Writer
	isTTY        bool
	mu           sync.Mutex
	start        time.Time
	dnDone       bool  // download segment shown at all
	dnN          int   // files
	dnB          int64 // bytes
	resOn        bool  // exact results segment shown (a batch landed)
	resN         int   // classified result records so far
	resProj      int64 // ~results projection from the preflight (0 = none)
	resProjExact bool
	upOn         bool  // upload segment shown
	upB          int64 // uploaded bytes
	upTot        int64 // spool total (0 = unknown)
	active       bool  // a rewritten line is on screen
	lastLog      int   // last sparse non-TTY print (files)
	tick         *time.Ticker
	done         chan struct{}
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

// results records the live RESULT dimension (addendum — the meaning
// behind the file count): cumulative classified result records as
// batches land. Exact once present.
func (p *progressLine) results(n int) {
	p.mu.Lock()
	p.resOn, p.resN = true, n
	p.mu.Unlock()
	p.render()
}

// resultsProjected seeds the ~results projection from the preflight
// estimate — shown until the first batch lands an exact count.
func (p *progressLine) resultsProjected(r int64, exact bool) {
	p.mu.Lock()
	p.resProj, p.resProjExact = r, exact
	p.mu.Unlock()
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
	if p.resOn {
		fmt.Fprintf(&b, "  ·  %s test results", humanCount(p.resN))
	} else if p.resProj > 0 {
		fmt.Fprintf(&b, "  ·  %s%s test results", tildeMark(p.resProjExact), humanCount(int(p.resProj)))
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

// update renders the current poll's snapshot. The RESULT dimension
// rides alongside the file counters (addendum — the progress line's
// meaning): resultsSoFar goes exact as batches land, against the
// estimate's ~results projection (0/−1 = unknown/not projected).
func (p *jobProgressLine) update(s jobProgress) {
	if !p.isTTY {
		if s.Phase == p.lastLog {
			return
		}
		p.lastLog = s.Phase
		fmt.Fprintf(p.w, "testorama upload: remote import — %s\n", p.detail(s))
		return
	}
	fmt.Fprint(p.w, "\r\x1b[2K⠋ "+elapsed(p.start)+"  "+p.detail(s))
	p.active = true
}

// jobProgress is one poll's snapshot: the live fetch counters, the
// preflight projections (files −1 = unknown; results −1 = not
// projected), and the ingest counts once they start landing.
type jobProgress struct {
	Phase                string
	FilesFetched         int64
	BytesFetched         int64
	EstimateFiles        int64
	EstimateFilesExact   bool
	ResultsSoFar         int64
	EstimateResults      int64
	EstimateResultsExact bool
	Counts               map[string]int
}

func (p *jobProgressLine) detail(s jobProgress) string {
	switch {
	case s.FilesFetched > 0 || s.ResultsSoFar > 0 || s.EstimateResults > 0:
		var b strings.Builder
		fmt.Fprintf(&b, "%s:", s.Phase)
		if s.FilesFetched > 0 {
			// The file TOTAL only renders when the projection is a FILE-kind
			// projection (exact or attachment-density-folded): a static
			// report that only knows its RESULT count renders no file total —
			// '↓ 3,398/~757 files' (files over results) was the owner's line.
			if s.EstimateFiles > 0 {
				tilde := "~"
				if s.EstimateFilesExact {
					tilde = ""
				}
				fmt.Fprintf(&b, " ↓ %s/%s%s files (%s)", humanCount(int(s.FilesFetched)), tilde,
					humanCount(int(s.EstimateFiles)), units.Format(s.BytesFetched))
			} else {
				fmt.Fprintf(&b, " ↓ %s files (%s)", humanCount(int(s.FilesFetched)), units.Format(s.BytesFetched))
			}
		}
		// The RESULT dimension: exact once batches land, ~projected before.
		if s.ResultsSoFar > 0 {
			fmt.Fprintf(&b, " · %s test results", humanCount(int(s.ResultsSoFar)))
		} else if s.EstimateResults > 0 {
			fmt.Fprintf(&b, " · ~%s test results", humanCount(int(s.EstimateResults)))
		}
		return b.String()
	case len(s.Counts) > 0:
		return fmt.Sprintf("%s: imported %d, deduped %d, quarantined %d",
			s.Phase, s.Counts["imported"], s.Counts["deduped"], s.Counts["quarantined"])
	default:
		return s.Phase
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
