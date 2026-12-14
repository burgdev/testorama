package main

// convert.go — the mapping from the bundle's relational object graph
// to the native allure-results layout, ported from Allure 3's xcresult
// reader (the legacy xcresulttool API parser; see README for the law
// list). Everything behavioral is pinned by xcresult_test.go against
// the vendored oracle bundles:
//
//   - one TestCaseRun → one result; fullName = identifier URL; name =
//     display summary ?? function name; testMethod label = function name
//   - statuses: Success | Expected Failure → passed; Failure → failed,
//     or broken when the worst failure step is a thrown error; Skipped
//     → skipped; anything else unknown
//   - failures (TestIssues) and expected failures (ExpectedFailures)
//     become zero-duration steps (message = compact description,
//     expected ones prefixed with the failure reason; trace = the
//     symbolicated call stack); steps/tests aggregate worst-status +
//     the oracle's "N failures have occured…" messages
//   - activities → nested steps sorted chronologically (stable);
//     attachment-container activities flatten to attachments;
//     "allure.*" activities apply the Allure API (apicall.go)
//   - labels: host (the Mac driving the run), package (project.bundle),
//     testClass (suite ids joined by dots), testMethod, parentSuite
//     (bundle) / suite / subSuite (suite display names), tags
//   - parameters: device (+ details when several destinations),
//     repetition (excluded), test plan (excluded, when several),
//     test arguments (parameter name ?? label, value description)
//   - attachments: payload from Data/data.<ref>, typed by UTI → media
//     type, nameless ones default "Attachment"/"Attachment N"
//
// Divergences (README): precondition/expectedResult dropped (no
// allure2 channel); results anchor at their ACTION's start (the oracle
// carries duration only — Testorama needs a timeline, same anchoring
// law as the core JUnit parser); deterministic uuids + parameter-folded
// historyIds (the oracle randomUUIDs).
//
// Structure: the conversion builds a NODE TREE (steps and attachment
// pseudo-nodes interleaved exactly where the oracle nests them), then
// one render pass lifts attachment pseudo-nodes into their parent's
// `attachments` array (the allure2 shape) — nesting, per-level default
// naming and payload emission happen in that one place.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// --- output shapes ------------------------------------------------------------------

type attachmentRef struct {
	Name   string `json:"name"`
	Source string `json:"source"`
	Type   string `json:"type,omitempty"`
}

type statusDet struct {
	Message string `json:"message,omitempty"`
	Trace   string `json:"trace,omitempty"`
	Flaky   *bool  `json:"flaky,omitempty"`
	Known   *bool  `json:"known,omitempty"`
	Muted   *bool  `json:"muted,omitempty"`
}

type paramOut struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Excluded bool   `json:"excluded,omitempty"`
	Hidden   bool   `json:"hidden,omitempty"`
	Masked   bool   `json:"masked,omitempty"`
}

type linkOut struct {
	Name string `json:"name,omitempty"`
	URL  string `json:"url"`
	Type string `json:"type,omitempty"`
}

type labelOut struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type stepOut struct {
	Name        string          `json:"name"`
	Status      string          `json:"status"`
	StatusDet   *statusDet      `json:"statusDetails,omitempty"`
	Start       int64           `json:"start,omitempty"`
	Stop        int64           `json:"stop,omitempty"`
	Attachments []attachmentRef `json:"attachments,omitempty"`
	Steps       []stepOut       `json:"steps,omitempty"`
}

type resultOut struct {
	UUID        string          `json:"uuid"`
	HistoryID   string          `json:"historyId"`
	Name        string          `json:"name"`
	FullName    string          `json:"fullName"`
	Description string          `json:"description,omitempty"`
	Status      string          `json:"status"`
	StatusDet   *statusDet      `json:"statusDetails,omitempty"`
	Stage       string          `json:"stage"`
	Start       int64           `json:"start,omitempty"`
	Stop        int64           `json:"stop,omitempty"`
	Labels      []labelOut      `json:"labels,omitempty"`
	Parameters  []paramOut      `json:"parameters,omitempty"`
	Links       []linkOut       `json:"links,omitempty"`
	Attachments []attachmentRef `json:"attachments,omitempty"`
	Steps       []stepOut       `json:"steps,omitempty"`
}

// convertResult is the small wire summary.
type convertResult struct {
	Results   int               `json:"results"`
	Files     int               `json:"files"`
	Warnings  []string          `json:"warnings,omitempty"`
	Checksums map[string]string `json:"checksums"`
}

// scratchWriter accumulates scratch output + checksums.
type scratchWriter struct {
	dir   string
	sums  map[string]string
	files int
}

func (w *scratchWriter) write(name string, data []byte) error {
	if err := os.WriteFile(filepath.Join(w.dir, name), data, 0o600); err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	w.sums[name] = hex.EncodeToString(sum[:])
	w.files++
	return nil
}

// --- the node tree -------------------------------------------------------------------

// node is one step or attachment pseudo-node in the oracle's nesting.
type node struct {
	attachment bool

	// attachment payload fields
	attName    string
	attType    string
	attPayload []byte

	// step fields
	name     string
	status   string
	message  string
	trace    string
	start    int64
	stop     int64
	hasStart bool
	hasStop  bool
	children []*node
}

// renderNode lifts attachment pseudo-nodes into the parent's attachment
// list and applies the per-level default naming ("Attachment"/
// "Attachment N" — the oracle's fillDefaultAttachmentNames).
func renderNode(n *node, w *scratchWriter, prefix string) (stepOut, bool) {
	children := renderChildren(n.children, w, prefix)
	s := stepOut{
		Name:        n.name,
		Status:      n.status,
		Steps:       children.steps,
		Attachments: children.attachments,
	}
	if n.message != "" || n.trace != "" {
		s.StatusDet = &statusDet{Message: n.message, Trace: n.trace}
	}
	if n.hasStart {
		s.Start = n.start
	}
	if n.hasStop {
		s.Stop = n.stop
	}
	return s, true
}

type renderedChildren struct {
	steps       []stepOut
	attachments []attachmentRef
}

func renderChildren(nodes []*node, w *scratchWriter, prefix string) renderedChildren {
	var out renderedChildren
	// Default names: count attachment pseudo-nodes at THIS level (the
	// oracle's fillDefaultAttachmentNames — direct children only).
	attTotal := 0
	for _, c := range nodes {
		if c.attachment {
			attTotal++
		}
	}
	attIdx := 0
	for _, c := range nodes {
		if c.attachment {
			name := c.attName
			if name == "" {
				if attTotal > 1 {
					name = fmt.Sprintf("Attachment %d", attIdx+1)
				} else {
					name = "Attachment"
				}
			}
			attIdx++
			fname := fmt.Sprintf("%s-att-%03d", prefix, attIdx)
			if w != nil {
				if err := w.write(fname, c.attPayload); err != nil {
					continue // scratch failure: skip the ref, keep converting
				}
			}
			out.attachments = append(out.attachments, attachmentRef{Name: name, Source: fname, Type: c.attType})
			continue
		}
		if s, ok := renderNode(c, w, prefix); ok {
			out.steps = append(out.steps, s)
		}
	}
	return out
}

// --- the convert --------------------------------------------------------------------

// convert walks src (a bundle, or a directory holding bundles) and
// writes allure-results into scratchDir.
func convert(p convertParams, cancelled func() bool, prog func(done, total int)) (*convertResult, error) {
	out := &convertResult{Checksums: map[string]string{}}
	w := &scratchWriter{dir: p.ScratchDir, sums: out.Checksums}

	fi, err := os.Stat(p.Path)
	if err != nil {
		return nil, fmt.Errorf("xcresult: source unreadable: %w", err)
	}
	if !fi.IsDir() {
		return nil, fmt.Errorf("xcresult: not a bundle directory: %s", p.Path)
	}
	var bundles []string
	if isXcresultBundle(p.Path) {
		bundles = []string{p.Path}
	} else {
		_ = filepath.WalkDir(p.Path, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil // unreadable candidates are skipped, never fatal
			}
			isDir := d.IsDir()
			if !isDir && d.Type()&os.ModeSymlink != 0 {
				if fi, serr := os.Stat(path); serr == nil && fi.IsDir() {
					isDir = true
				}
			}
			if isDir && isXcresultBundle(path) {
				bundles = append(bundles, path)
			}
			return nil
		})
		sort.Strings(bundles)
	}
	if len(bundles) == 0 {
		return nil, fmt.Errorf("xcresult: no Xcode result bundles at %s", p.Path)
	}

	type loaded struct {
		rel string
		b   *xcBundle
	}
	var all []loaded
	for _, dir := range bundles {
		if cancelled() {
			return nil, fmt.Errorf("xcresult: cancelled")
		}
		b, lerr := loadBundle(dir)
		if lerr != nil {
			out.Warnings = append(out.Warnings, fmt.Sprintf("skipped %s: %v", bundleRel(p.Path, dir), lerr))
			continue
		}
		all = append(all, loaded{rel: bundleRel(p.Path, dir), b: b})
	}
	total := 0
	for _, l := range all {
		total += len(l.b.caseRuns)
	}
	done := 0
	for _, l := range all {
		if cancelled() {
			return nil, fmt.Errorf("xcresult: cancelled")
		}
		convertBundle(w, out, l.rel, l.b, &done, total, prog)
	}
	prog(total, total)
	if out.Results == 0 {
		return nil, fmt.Errorf("xcresult: no test results in %s", p.Path)
	}
	out.Files = w.files
	return out, nil
}

// destView is one run destination, pre-resolved (oracle's
// parseDestination: display name, host machine name, target details).
type destView struct {
	name         string
	hostName     string
	targetDetail string
}

// convertBundle converts every test-case run of one bundle.
func convertBundle(w *scratchWriter, out *convertResult, rel string, b *xcBundle, done *int, total int, prog func(int, int)) {
	dests := map[int64]destView{}
	for id, d := range b.dests {
		v := destView{name: d.name}
		if dev, ok := b.devices[d.deviceFk]; ok {
			var parts []string
			if dev.modelName != "" {
				parts = append(parts, dev.modelName)
			}
			if d.arch != "" {
				parts = append(parts, d.arch)
			}
			if dev.hasPlatform {
				osPart := b.platforms[dev.platformFk]
				if dev.osVersion != "" {
					if osPart != "" {
						osPart += " "
					}
					osPart += dev.osVersion
				}
				if osPart != "" {
					parts = append(parts, osPart)
				}
			}
			v.targetDetail = strings.Join(parts, ", ")
		}
		dests[id] = v
	}
	planNames := map[int64]string{}
	for _, pr := range b.planRuns {
		if n, ok := b.testPlans[pr.testPlanFk]; ok {
			planNames[pr.actionFk] = n
		}
	}
	// multiTarget: >1 distinct destination names; multiTestPlan: >1
	// distinct plan names (the oracle's rules).
	distinctDest := map[string]bool{}
	for _, v := range dests {
		if v.name != "" {
			distinctDest[v.name] = true
		}
	}
	distinctPlans := map[string]bool{}
	for _, n := range planNames {
		if n != "" {
			distinctPlans[n] = true
		}
	}
	multiTarget := len(distinctDest) > 1
	multiTestPlan := len(distinctPlans) > 1

	// Actions by rowid; suite-run → bundle/action resolution walks UP the
	// suite-run chain (nested runs carry NULL testableRun_fk — only
	// roots link to the testable run that owns the plan-run/action).
	actions := map[int64]*xcAction{}
	for i := range b.actions {
		actions[b.actions[i].rowID] = &b.actions[i]
	}
	rootOfSuiteRun := func(srID int64) *xcSuiteRun {
		seen := map[int64]bool{}
		sr, ok := b.suiteRuns[srID]
		for ok && !seen[sr.rowID] {
			seen[sr.rowID] = true
			if sr.testableRunFk != 0 {
				return sr
			}
			sr, ok = b.suiteRuns[sr.parentFk]
		}
		return nil
	}
	actionOfSuiteRun := map[int64]*xcAction{} // suiteRun rowid → owning action
	bundleOfSuiteRun := map[int64]string{}    // suiteRun rowid → bundle name
	bundleOfTableRun := map[int64]string{}
	for _, tr := range b.tableRuns {
		if t, ok := b.testables[tr.testableFk]; ok && t.name != "" {
			bundleOfTableRun[tr.rowID] = t.name
		}
	}
	for srID := range b.suiteRuns {
		if root := rootOfSuiteRun(srID); root != nil {
			if n := bundleOfTableRun[root.testableRunFk]; n != "" {
				bundleOfSuiteRun[srID] = n
			}
			if tr, ok := b.tableRuns[root.testableRunFk]; ok {
				for pi := range b.planRuns {
					if b.planRuns[pi].rowID == tr.planRunFk {
						if a, ok := actions[b.planRuns[pi].actionFk]; ok {
							actionOfSuiteRun[srID] = a
						}
					}
				}
			}
		}
	}

	for i := range b.caseRuns {
		run := b.caseRuns[i]
		*done++
		if *done%5 == 0 {
			prog(*done, total)
		}
		tc := b.cases[run.testCaseFk]
		if tc == nil {
			continue
		}
		var act *xcAction
		if a, ok := actionOfSuiteRun[run.testSuiteRunFk]; ok {
			act = a
		}
		var dest destView
		var planName string
		if act != nil {
			dest = dests[act.runDestFk]
			planName = planNames[act.rowID]
			// hostName: the machine DRIVING the run (the oracle's
			// localComputerRecord — Actions.host_fk), NOT the destination
			// device (an iPhone simulator run is hosted on the Mac).
			if dev, ok := b.devices[act.hostFk]; ok {
				dest.hostName = dev.name
			}
		}
		bundleName := "The test bundle name is not defined"
		if n := bundleOfSuiteRun[run.testSuiteRunFk]; n != "" {
			bundleName = n
		}
		writeCaseRun(w, out, rel, b, run, tc, act, dest, planName, bundleName, multiTarget, multiTestPlan)
	}
}

// failEntry is one failure/expected-failure map entry (the oracle's
// FailureMapValue: the step node — attachments already ride its
// children — and the top-level flag).
type failEntry struct {
	node  *node
	isTop bool
}

// writeCaseRun converts one TestCaseRun into one result (+ attachments).
func writeCaseRun(w *scratchWriter, out *convertResult, rel string, b *xcBundle, run xcCaseRun, tc *xcCase, act *xcAction, dest destView, planName, bundleName string, multiTarget, multiTestPlan bool) {
	// fullName = identifier URL (deterministic digest fallback; the
	// oracle randomUUIDs — our dedupe law).
	fullName := tc.uri
	if fullName == "" {
		fullName = shaHex("xcresult-fullname:" + rel + ":" + fmt.Sprint(tc.rowID) + ":" + fmt.Sprint(run.rowID))
	}
	uuid := shaHex("xcresult:" + rel + ":" + fullName + ":" + fmt.Sprint(run.rowID))

	name := tc.summary
	if name == "" {
		name = tc.name
	}
	if name == "" {
		name = "The test name is not defined"
	}

	// The failure map (oracle's #processFailures): TestIssues of this
	// run first, then ExpectedFailures — insertion order preserved.
	fails := map[string]*failEntry{}
	var failOrder []string
	addIssue := func(key string, iss *xcIssue, status, mappedMessage string, isTop bool) {
		n := &node{
			name:     iss.compactDescription,
			status:   status,
			message:  mappedMessage,
			trace:    b.traces[iss.sourceCtxFk],
			start:    appleMs(iss.timestamp, iss.hasTimestamp),
			stop:     appleMs(iss.timestamp, iss.hasTimestamp),
			hasStart: iss.hasTimestamp,
			hasStop:  iss.hasTimestamp,
		}
		for _, a := range b.attachByIssue[iss.rowID] {
			n.children = append(n.children, attachmentNode(b, a))
		}
		fails[key] = &failEntry{node: n, isTop: isTop}
		failOrder = append(failOrder, key)
	}
	for _, iss := range sortedIssues(b) {
		if iss.testCaseRunFk == run.rowID && iss.uuid != "" {
			addIssue(iss.uuid, iss, failureStepStatus(iss.issueType), iss.compactDescription, iss.isTopLevel)
		}
	}
	for _, ef := range b.expected {
		if ef.testCaseRunFk != run.rowID || ef.uuid == "" {
			continue
		}
		iss := b.issues[ef.issueFk]
		prefix := ef.failureReason
		if prefix == "" {
			prefix = "Expected failure"
		}
		if iss != nil {
			msg := prefix
			if iss.compactDescription != "" {
				msg = prependTitle(prefix+":", iss.compactDescription, 2)
			}
			// Keyed by the EXPECTED FAILURE's uuid — that is what the
			// activities' expectedFailureIDs reference (the oracle's
			// FailureMap keys; the issue's own uuid stays free for a
			// plain-failure entry).
			addIssue(ef.uuid, iss, "passed", msg, ef.isTopLevel)
		} else {
			n := &node{name: prefix, status: "passed", message: prefix}
			fails[ef.uuid] = &failEntry{node: n, isTop: ef.isTopLevel}
			failOrder = append(failOrder, ef.uuid)
		}
	}

	// Activities → step tree (+ api calls).
	activitySteps, apiCalls := processActivities(b, run.rowID, fails)

	// Test-level failure resolution (oracle's resolveTestFailures).
	var allFailNodes []*node
	for _, id := range failOrder {
		allFailNodes = append(allFailNodes, fails[id].node)
	}
	var topFailNodes []*node
	for _, id := range failOrder {
		if fails[id].isTop {
			topFailNodes = append(topFailNodes, fails[id].node)
		}
	}
	message, trace, worstStep := "", "", ""
	if status, msg, tr, found := worstStatusWithDetailsNodes(allFailNodes); found {
		worstStep = status
		if len(allFailNodes) == 1 || msg != "" || tr != "" {
			message, trace = msg, tr
		}
	}
	if message == "" && trace == "" && worstStep == "" {
		if n := b.skipNotices[run.skipNoticeFk]; n != nil {
			message = n.message
			if l, ok := convertTraceLine("", n.fileName, n.lineNumber, n.hasLine); ok {
				trace = l
			}
		}
	}
	status := resolveTestStatus(run.result, worstStep)

	res := resultOut{
		UUID:     uuid,
		Name:     name,
		FullName: fullName,
		Status:   status,
		Stage:    "finished",
	}
	if message != "" || trace != "" {
		res.StatusDet = &statusDet{Message: message, Trace: trace}
	}

	// Time anchor: the action's start (README divergence note); the
	// duration rides stop − start from the run's own duration.
	if act != nil && act.hasStarted {
		res.Start = appleMs(act.started, true)
	}
	if res.Start > 0 {
		res.Stop = res.Start + secondsToMs(run.duration, run.hasDuration)
	} else if run.hasDuration {
		res.Stop = secondsToMs(run.duration, true)
	}

	// Labels + parameters + links.
	res.Labels = createTestLabels(dest.hostName, parseProjectName(fullName), bundleName, suiteViews(b, tc), tc.name, b.tagsByCase[tc.rowID])
	var params []paramOut
	if multiTestPlan && planName != "" {
		params = append(params, paramOut{Name: "Test Plan", Value: planName, Excluded: true})
	}
	if dest.name != "" {
		params = append(params, paramOut{Name: "Device", Value: dest.name})
		if multiTarget && dest.targetDetail != "" {
			params = append(params, paramOut{Name: "Device Details", Value: dest.targetDetail, Excluded: true})
		}
	}
	if rp := b.repetitions[run.repetitionFk]; rp != nil && rp.repetition != 0 {
		v := fmt.Sprintf("Repetition %d", rp.repetition)
		if rp.total != 0 {
			v = fmt.Sprintf("Repetition %d of %d", rp.repetition, rp.total)
		}
		params = append(params, paramOut{Name: "Repetition", Value: v, Excluded: true})
	}
	for _, arg := range b.arguments[run.rowID] {
		pn := b.parameters[arg.parameterFk]
		argName := ""
		if pn != nil {
			argName = pn.name
			if argName == "" {
				argName = pn.label
			}
		}
		val := b.testValues[arg.testValueFk]
		if argName != "" && val != "" {
			params = append(params, paramOut{Name: argName, Value: val})
		}
	}
	res.Parameters = params
	res.HistoryID = historyID(fullName, params)

	for _, ti := range b.trackedByCase[tc.rowID] {
		linkName := ti.title
		linkURL := ti.url
		if linkURL == "" {
			linkURL = ti.identifier
		}
		if linkName == "" && ti.identifier != "" {
			linkName = "Issue " + ti.identifier
		}
		if linkURL != "" {
			res.Links = append(res.Links, linkOut{Name: linkName, URL: linkURL, Type: "issue"})
		}
	}

	// Render the step tree (attachments lift into their parents; the
	// result's own attachment children lift into res.Attachments). The
	// TEST-level list is chronologically sorted (the oracle's
	// toSortedSteps(activitySteps, failureSteps)).
	rendered := renderChildren(toSortedNodes(activitySteps, topFailNodes), w, uuid)
	res.Steps = rendered.steps
	res.Attachments = rendered.attachments

	applyAPICalls(&res, apiCalls)

	raw, merr := json.Marshal(res)
	if merr != nil {
		return
	}
	if err := w.write(uuid+"-result.json", raw); err != nil {
		return
	}
	out.Results++
}

// sortedIssues returns TestIssues in a stable rowid order (map range
// would scramble the failure-map insertion order the oracle pins).
func sortedIssues(b *xcBundle) []*xcIssue {
	ids := make([]int64, 0, len(b.issues))
	for id := range b.issues {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	out := make([]*xcIssue, 0, len(ids))
	for _, id := range ids {
		out = append(out, b.issues[id])
	}
	return out
}

// attachmentNode builds one attachment pseudo-node from a row (payload
// read from the bundle store; names mapped for well-known captures).
func attachmentNode(b *xcBundle, a xcAttachment) *node {
	n := &node{
		attachment: true,
		attName:    mapWellKnownAttachmentName(a.name, a.hasName, appleMs(a.timestamp, a.hasTimestamp)),
		attType:    mediaTypeByUTI(a.uti),
	}
	if p := payloadRefPath(b.dir, a.payloadRef); p != "" {
		if data, err := os.ReadFile(p); err == nil { //nolint:gosec // bundle-store path confined to the staged bundle
			n.attPayload = maybeDecompress(data)
		}
	}
	return n
}

// mapWellKnownAttachmentName mirrors mapWellKnownAttachmentName
// (auto screen recording / legacy screenshot captures).
func mapWellKnownAttachmentName(name string, hasName bool, ts int64) string {
	if !hasName {
		return ""
	}
	switch name {
	case "kXCTAttachmentScreenRecording":
		return "Screen Recording"
	case "kXCTAttachmentLegacyScreenImageData":
		if ts > 0 {
			return fmt.Sprintf("Screenshot at %d", ts)
		}
		return "Screenshot"
	default:
		return name
	}
}

// maybeDecompress transparently decodes a zstd-framed payload (the
// bundle store compresses some blobs; attachment payloads are usually
// raw, but a framed one must decode).
func maybeDecompress(data []byte) []byte {
	if len(data) < 4 || data[0] != 0x28 || data[1] != 0xB5 || data[2] != 0x2F || data[3] != 0xFD {
		return data
	}
	if out, err := zstdDecompress(data); err == nil {
		return out
	}
	return data
}

// failureStepStatus mirrors resolveFailureStepStatus.
func failureStepStatus(issueType string) string {
	if issueType == "Thrown Error" {
		return "broken"
	}
	return "failed"
}

// resolveTestStatus mirrors resolveTestStatus.
func resolveTestStatus(result string, worstStep string) string {
	switch result {
	case "Success", "Expected Failure":
		return "passed"
	case "Failure":
		if worstStep == "broken" {
			return "broken"
		}
		return "failed"
	case "Skipped":
		return "skipped"
	default:
		return "unknown"
	}
}

// convertTraceLine mirrors the oracle's convertTraceLine.
func convertTraceLine(symbolName, filename string, line int64, hasLine bool) (string, bool) {
	if filename == "/<compiler-generated>" {
		return "", false
	}
	locationPart := ""
	if filename != "" {
		if hasLine {
			locationPart = fmt.Sprintf("%s:%d", filename, line)
		} else {
			locationPart = filename
		}
	}
	switch {
	case symbolName != "" && locationPart != "":
		return fmt.Sprintf("%s at %s", symbolName, locationPart), true
	case symbolName != "":
		return fmt.Sprintf("In %s", symbolName), true
	case locationPart != "":
		return fmt.Sprintf("At %s", locationPart), true
	default:
		return "", false
	}
}

// prependTitle mirrors the oracle's prependTitle.
func prependTitle(title, text string, spaces int) string {
	pad := strings.Repeat(" ", spaces)
	lines := []string{title}
	for _, l := range strings.Split(text, "\n") {
		lines = append(lines, pad+l)
	}
	return strings.Join(lines, "\n")
}

// statusPriority: failed < broken < unknown < skipped < passed.
func statusPriority(s string) int {
	switch s {
	case "failed":
		return 0
	case "broken":
		return 1
	case "unknown":
		return 2
	case "skipped":
		return 3
	default:
		return 4
	}
}

// worstStatusWithDetailsNodes mirrors getWorstStatusWithDetails over
// failure nodes (stable sort, first wins ties) plus the aggregated
// "N failures have occured…" message composition.
func worstStatusWithDetailsNodes(nodes []*node) (status, message, trace string, found bool) {
	if len(nodes) == 0 {
		return "", "", "", false
	}
	sorted := append([]*node(nil), nodes...)
	sort.SliceStable(sorted, func(i, j int) bool {
		return statusPriority(sorted[i].status) < statusPriority(sorted[j].status)
	})
	w := sorted[0]
	msg := w.message
	switch len(nodes) {
	case 1:
		// single failure: its message verbatim
	default:
		expected := 0
		for _, n := range nodes {
			if n.status == "passed" {
				expected++
			}
		}
		var summary, prefix string
		switch {
		case expected == len(nodes):
			summary = fmt.Sprintf("%d expected failures have occured", len(nodes))
			prefix = "The first one is"
		case expected == 0:
			summary = fmt.Sprintf("%d failures have occured", len(nodes))
			prefix = "The first one is"
		default:
			summary = fmt.Sprintf("%d failures have occured (%d expected)", len(nodes), expected)
			prefix = "The first unexpected one is"
		}
		if msg != "" {
			msg = prependTitle(summary+". "+prefix+":", msg, 2)
		} else {
			msg = summary
		}
	}
	return w.status, msg, w.trace, true
}

// processActivities mirrors #processActivities: the activity forest →
// step nodes (attachment containers flatten, api activities hoist,
// failure steps resolve per level with transitive aggregation).
func processActivities(b *xcBundle, runFk int64, fails map[string]*failEntry) ([]*node, []apiCall) {
	var walk func(acts []*xcActivity) (steps []*node, failureSteps []*node, calls []apiCall)
	walk = func(acts []*xcActivity) ([]*node, []*node, []apiCall) {
		var steps []*node
		var failureSteps []*node
		var calls []apiCall
		for _, a := range acts {
			attNodes := attachmentNodes(b, a.rowID)
			if a.activityType == "com.apple.dt.xctest.activity-type.attachmentContainer" {
				steps = append(steps, attNodes...)
				continue
			}
			title := a.title
			if len(attNodes) == 0 && len(a.children) == 0 && len(a.failureIDs) == 0 {
				if call, ok := parseAllureAPIActivity(title); ok {
					calls = append(calls, call)
					continue
				}
			}
			subSteps, subFailures, subCalls := walk(a.children)
			calls = append(calls, subCalls...)

			var direct []*node
			for _, id := range append(append([]string(nil), a.failureIDs...), a.expectedFailIDs...) {
				if f := fails[id]; f != nil {
					direct = append(direct, f.node)
				} else {
					direct = append(direct, &node{
						status:  "broken",
						message: "An unknown failure has occured",
					})
				}
			}
			transitive := toSortedNodes(direct, subFailures)
			st, msg, trace, found := worstStatusWithDetailsNodes(transitive)

			name := title
			if name == "" {
				name = "The test name is not defined"
			}
			step := &node{
				name:     name,
				children: toSortedNodes(attNodes, subSteps, direct),
				hasStart: a.hasStart,
				start:    appleMs(a.startTime, a.hasStart),
				hasStop:  a.hasFinish,
				stop:     appleMs(a.finishTime, a.hasFinish),
			}
			if found {
				step.status = st
				step.message = msg
				step.trace = trace
			} else {
				step.status = "passed"
			}
			steps = append(steps, step)
			failureSteps = append(failureSteps, transitive...)
		}
		return steps, failureSteps, calls
	}
	steps, _, calls := walk(rootActivities(b, runFk))
	return steps, calls
}

// rootActivities returns a run's root activities in sibling order
// (orderInParent, then rowid).
func rootActivities(b *xcBundle, runFk int64) []*xcActivity {
	var roots []*xcActivity
	for _, a := range b.activities {
		if a.testCaseRunFk == runFk && a.parentFk == 0 {
			roots = append(roots, a)
		}
	}
	sort.SliceStable(roots, func(i, j int) bool {
		if roots[i].orderHint != roots[j].orderHint {
			return roots[i].orderHint < roots[j].orderHint
		}
		return roots[i].rowID < roots[j].rowID
	})
	return roots
}

// attachmentNodes builds the attachment pseudo-nodes of one activity.
func attachmentNodes(b *xcBundle, activityFk int64) []*node {
	var out []*node
	for _, a := range b.attachByActivity[activityFk] {
		out = append(out, attachmentNode(b, a))
	}
	return out
}

// toSortedNodes mirrors toSortedSteps (concat + stable chronological).
func toSortedNodes(lists ...[]*node) []*node {
	var all []*node
	for _, l := range lists {
		all = append(all, l...)
	}
	sort.SliceStable(all, func(i, j int) bool {
		return all[i].start < all[j].start || (all[i].start == all[j].start && all[i].stop < all[j].stop)
	})
	return all
}

// createTestLabels mirrors the oracle's createTestLabels.
func createTestLabels(hostName, projectName, bundle string, suites []suiteView, functionName string, tags []string) []labelOut {
	var labels []labelOut
	if hostName != "" {
		labels = append(labels, labelOut{Name: "host", Value: hostName})
	}
	var pkg []string
	if projectName != "" {
		pkg = append(pkg, projectName)
	}
	if bundle != "" {
		pkg = append(pkg, bundle)
	}
	if len(pkg) > 0 {
		labels = append(labels, labelOut{Name: "package", Value: strings.Join(pkg, ".")})
	}
	var ids []string
	for _, s := range suites {
		ids = append(ids, s.id)
	}
	if len(ids) > 0 {
		labels = append(labels, labelOut{Name: "testClass", Value: strings.Join(ids, ".")})
	}
	if functionName != "" {
		labels = append(labels, labelOut{Name: "testMethod", Value: functionName})
	}
	if bundle != "" {
		labels = append(labels, labelOut{Name: "parentSuite", Value: bundle})
	}
	if len(suites) > 0 {
		labels = append(labels, labelOut{Name: "suite", Value: suites[0].name})
	}
	if len(suites) > 1 {
		var subs []string
		for _, s := range suites[1:] {
			subs = append(subs, s.name)
		}
		labels = append(labels, labelOut{Name: "subSuite", Value: strings.Join(subs, " > ")})
	}
	for _, t := range tags {
		labels = append(labels, labelOut{Name: "tag", Value: t})
	}
	return labels
}

// suiteView is one suite hop on the path to a test (oracle's Suite).
type suiteView struct {
	id   string // the identifier (testClass joins these)
	name string // the display name (summary ?? id)
	uri  string
}

// suiteViews walks tc's suite chain root→leaf, applying the oracle's
// withNewSuite filter: a suite survives only when its URI is a prefix
// of the next hop's URI — and, transitively, of the TEST's own URI
// (the oracle's stated law: "filter out all suites that doesn't exist
// in the test's URI" — Xcode's synthetic $TopLevelTests group and
// UI-test "Selected tests" groups drop out; cycles break safely).
func suiteViews(b *xcBundle, tc *xcCase) []suiteView {
	var chain []*xcSuite
	seen := map[int64]bool{}
	for s := b.suites[tc.suiteFk]; s != nil && !seen[s.rowID]; s = b.suites[s.parentFk] {
		seen[s.rowID] = true
		chain = append([]*xcSuite{s}, chain...)
	}
	// The test's URI anchors the chain: every surviving suite must be a
	// URI prefix of it (when both carry URIs).
	var out []suiteView
	for _, s := range chain {
		if s.uri != "" && tc.uri != "" && !strings.HasPrefix(tc.uri, s.uri) {
			continue
		}
		keep := true
		for _, parent := range out {
			if parent.uri != "" && s.uri != "" && !strings.HasPrefix(s.uri, parent.uri) {
				keep = false
				break
			}
		}
		if !keep {
			continue
		}
		name := s.summary
		if name == "" {
			name = s.id
		}
		if name == "" {
			name = "The test suite name is not defined"
		}
		out = append(out, suiteView{id: s.id, name: name, uri: s.uri})
	}
	return out
}

// parseProjectName mirrors the oracle's parseProjectName (identifier
// URL scheme test://com.apple.xcode/<project>/…).
func parseProjectName(rawURL string) string {
	const prefix = "test://com.apple.xcode/"
	if !strings.HasPrefix(rawURL, prefix) {
		return ""
	}
	rest := rawURL[len(prefix):]
	if i := strings.Index(rest, "/"); i >= 0 {
		if decoded, err := url.PathUnescape(rest[:i]); err == nil {
			return decoded
		}
		return rest[:i]
	}
	return ""
}

// appleMs converts Apple absolute time (seconds since 2001-01-01 UTC)
// to unix milliseconds.
func appleMs(t float64, ok bool) int64 {
	if !ok {
		return 0
	}
	return int64(math.Round((t + 978307200) * 1000))
}

// secondsToMs mirrors secondsToMilliseconds.
func secondsToMs(s float64, ok bool) int64 {
	if !ok {
		return 0
	}
	return int64(math.Round(s * 1000))
}

// historyID folds fullName + non-excluded parameter values.
func historyID(fullName string, params []paramOut) string {
	var sb strings.Builder
	sb.WriteString("xcresult-history:")
	sb.WriteString(fullName)
	for _, p := range params {
		if p.Excluded || p.Hidden {
			continue
		}
		sb.WriteString("|")
		sb.WriteString(p.Name)
		sb.WriteString("=")
		sb.WriteString(p.Value)
	}
	return shaHex(sb.String())
}
