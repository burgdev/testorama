package main

// db.go — the read-only load of the bundle's relational object store
// (the Xcode 16+ xcresulttool storage backend). Each table maps 1:1 to
// a legacy-API object type; rowids ARE the legacy object ids (the FK
// columns reference them), so the loader keeps them.

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// --- object-graph rows ------------------------------------------------------------

type xcAction struct {
	rowID       int64
	testPlanFk  int64 // 0 = none
	hostFk      int64 // 0 = none
	runDestFk   int64 // 0 = none
	started     float64
	hasStarted  bool
	finished    float64
	hasFinished bool
}

type xcDest struct {
	name     string
	arch     string
	hasArch  bool
	deviceFk int64
}

type xcDevice struct {
	name        string
	modelName   string
	osVersion   string
	platformFk  int64
	hasPlatform bool
}

type xcTestable struct {
	rowID int64
	name  string
}

type xcSuite struct {
	rowID      int64
	id         string // the `name` column — the identifier the oracle's testClass joins
	name       string
	summary    string
	uri        string
	parentFk   int64 // 0 = none
	testableFk int64
}

type xcCase struct {
	rowID   int64
	name    string
	summary string
	uri     string
	suiteFk int64
}

type xcPlanRun struct {
	rowID      int64
	actionFk   int64
	testPlanFk int64
}

type xcTestableRun struct {
	rowID      int64
	planRunFk  int64
	testableFk int64
}

type xcSuiteRun struct {
	rowID         int64
	parentFk      int64 // 0 = root
	suiteFk       int64
	testableRunFk int64
}

type xcCaseRun struct {
	rowID          int64
	testCaseFk     int64
	testSuiteRunFk int64
	result         string
	duration       float64
	hasDuration    bool
	repetitionFk   int64 // 0 = none
	skipNoticeFk   int64 // 0 = none
}

type xcActivity struct {
	rowID           int64
	parentFk        int64 // 0 = root
	orderHint       int64 // orderInParent (sibling order)
	title           string
	activityType    string
	startTime       float64
	hasStart        bool
	finishTime      float64
	hasFinish       bool
	failureIDs      []string
	expectedFailIDs []string
	testCaseRunFk   int64
	children        []*xcActivity
}

type xcIssue struct {
	rowID              int64
	uuid               string
	issueType          string
	compactDescription string
	timestamp          float64
	hasTimestamp       bool
	isTopLevel         bool
	sourceCtxFk        int64 // 0 = none
	testCaseRunFk      int64 // 0 = none
}

type xcExpectedFailure struct {
	rowID         int64
	uuid          string
	failureReason string
	isTopLevel    bool
	issueFk       int64
	testCaseRunFk int64
}

type xcAttachment struct {
	rowID        int64
	name         string
	hasName      bool
	timestamp    float64
	hasTimestamp bool
	uti          string
	payloadRef   string
	filename     string // filenameOverride
	uuid         string
	activityFk   int64 // 0 = none
	testIssueFk  int64 // 0 = none
}

type xcSkipNotice struct {
	message    string
	fileName   string
	lineNumber int64
	hasLine    bool
}

type xcRepetition struct {
	rowID      int64
	repetition int64
	total      int64
}

type xcArgument struct {
	parameterFk int64
	testValueFk int64
}

type xcParameter struct {
	name  string
	label string
}

type xcTrackedIssue struct {
	identifier string
	title      string
	url        string
}

// --- the loaded bundle ------------------------------------------------------------

type xcBundle struct {
	dir string

	actions          []xcAction
	testPlans        map[int64]string
	dests            map[int64]xcDest
	devices          map[int64]xcDevice
	platforms        map[int64]string
	testables        map[int64]*xcTestable
	suites           map[int64]*xcSuite
	cases            map[int64]*xcCase
	planRuns         []xcPlanRun
	tableRuns        map[int64]*xcTestableRun
	suiteRuns        map[int64]*xcSuiteRun
	caseRuns         []xcCaseRun
	activities       map[int64]*xcActivity // by rowid, roots linked via children
	issues           map[int64]*xcIssue
	byUUID           map[string]*xcIssue
	expected         []xcExpectedFailure
	attachByActivity map[int64][]xcAttachment
	attachByIssue    map[int64][]xcAttachment
	skipNotices      map[int64]*xcSkipNotice
	repetitions      map[int64]*xcRepetition
	arguments        map[int64][]xcArgument // testCaseRunFk →
	parameters       map[int64]*xcParameter
	testValues       map[int64]string // rowid → description
	tagsByCase       map[int64][]string
	trackedByCase    map[int64][]xcTrackedIssue

	// source code traces: contextFk → joined trace lines
	traces map[int64]string
}

// loadBundle opens dir's object store and loads the whole graph.
func loadBundle(dir string) (*xcBundle, error) {
	db, err := openBundleDB(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = db.Close() }()
	b := &xcBundle{
		dir:              dir,
		testPlans:        map[int64]string{},
		dests:            map[int64]xcDest{},
		devices:          map[int64]xcDevice{},
		platforms:        map[int64]string{},
		testables:        map[int64]*xcTestable{},
		suites:           map[int64]*xcSuite{},
		cases:            map[int64]*xcCase{},
		tableRuns:        map[int64]*xcTestableRun{},
		suiteRuns:        map[int64]*xcSuiteRun{},
		activities:       map[int64]*xcActivity{},
		issues:           map[int64]*xcIssue{},
		byUUID:           map[string]*xcIssue{},
		attachByActivity: map[int64][]xcAttachment{},
		attachByIssue:    map[int64][]xcAttachment{},
		skipNotices:      map[int64]*xcSkipNotice{},
		repetitions:      map[int64]*xcRepetition{},
		arguments:        map[int64][]xcArgument{},
		parameters:       map[int64]*xcParameter{},
		testValues:       map[int64]string{},
		tagsByCase:       map[int64][]string{},
		trackedByCase:    map[int64][]xcTrackedIssue{},
		traces:           map[int64]string{},
	}

	if err = b.loadActions(db); err != nil {
		return nil, err
	}
	if err = b.loadLookups(db); err != nil {
		return nil, err
	}
	if err = b.loadTree(db); err != nil {
		return nil, err
	}
	if err = b.loadFailures(db); err != nil {
		return nil, err
	}
	if err = b.loadExtras(db); err != nil {
		return nil, err
	}
	return b, nil
}

func (b *xcBundle) loadActions(db *sql.DB) error {
	// The plugin's RPC carries no caller context (the host's cancel is a
	// flag, polled between bundles), so the read runs on the bare
	// context, as scanRows below does.
	rows, err := db.QueryContext(context.Background(), `select rowid, testPlan_fk, host_fk, runDestination_fk, started, finished from Actions order by rowid`)
	if err != nil {
		return fmt.Errorf("xcresult: Actions: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var a xcAction
		var plan, host, dest sql.NullInt64
		var started, finished sql.NullFloat64
		if err := rows.Scan(&a.rowID, &plan, &host, &dest, &started, &finished); err != nil {
			return err
		}
		a.testPlanFk, a.hostFk, a.runDestFk = nn(plan), nn(host), nn(dest)
		if started.Valid {
			a.started, a.hasStarted = started.Float64, true
		}
		if finished.Valid {
			a.finished, a.hasFinished = finished.Float64, true
		}
		b.actions = append(b.actions, a)
	}
	return rows.Err()
}

func (b *xcBundle) loadLookups(db *sql.DB) error {
	var err error
	if err = scanRows(db, `select rowid, name from TestPlans`, func(s scanner) error {
		var id int64
		var name sql.NullString
		if err := s.Scan(&id, &name); err != nil {
			return err
		}
		b.testPlans[id] = name.String
		return nil
	}); err != nil {
		return err
	}
	if err = scanRows(db, `select rowid, name, architecture, device_fk from RunDestinations`, func(s scanner) error {
		var id, device int64
		var name, arch sql.NullString
		if err := s.Scan(&id, &name, &arch, nullable(&device)); err != nil {
			return err
		}
		d := xcDest{name: name.String, deviceFk: device}
		if arch.Valid && arch.String != "" {
			d.arch, d.hasArch = arch.String, true
		}
		b.dests[id] = d
		return nil
	}); err != nil {
		return err
	}
	if err = scanRows(db, `select rowid, name, modelName, operatingSystemVersion, platform_fk from Devices`, func(s scanner) error {
		var id int64
		var name, model, osv sql.NullString
		var platform sql.NullInt64
		if err := s.Scan(&id, &name, &model, &osv, &platform); err != nil {
			return err
		}
		d := xcDevice{name: name.String, modelName: model.String, osVersion: osv.String}
		if platform.Valid {
			d.platformFk, d.hasPlatform = platform.Int64, true
		}
		b.devices[id] = d
		return nil
	}); err != nil {
		return err
	}
	if err = scanRows(db, `select rowid, userDescription from Platforms`, func(s scanner) error {
		var id int64
		var desc sql.NullString
		if err := s.Scan(&id, &desc); err != nil {
			return err
		}
		b.platforms[id] = desc.String
		return nil
	}); err != nil {
		return err
	}
	return nil
}

func (b *xcBundle) loadTree(db *sql.DB) error {
	var err error
	if err = scanRows(db, `select rowid, name from Testables`, func(s scanner) error {
		var id int64
		var name sql.NullString
		if err := s.Scan(&id, &name); err != nil {
			return err
		}
		b.testables[id] = &xcTestable{rowID: id, name: name.String}
		return nil
	}); err != nil {
		return err
	}
	if err = scanRows(db, `select rowid, name, summary, identifierURL, parentSuite_fk, testable_fk from TestSuites`, func(s scanner) error {
		var id, parent, testable int64
		var name, summary, uri sql.NullString
		if err := s.Scan(&id, &name, &summary, &uri, nullable(&parent), nullable(&testable)); err != nil {
			return err
		}
		b.suites[id] = &xcSuite{rowID: id, id: name.String, name: name.String, summary: summary.String, uri: uri.String, parentFk: parent, testableFk: testable}
		return nil
	}); err != nil {
		return err
	}
	if err = scanRows(db, `select rowid, name, summary, identifierURL, testSuite_fk from TestCases`, func(s scanner) error {
		var id, suite int64
		var name, summary, uri sql.NullString
		if err := s.Scan(&id, &name, &summary, &uri, nullable(&suite)); err != nil {
			return err
		}
		b.cases[id] = &xcCase{rowID: id, name: name.String, summary: summary.String, uri: uri.String, suiteFk: suite}
		return nil
	}); err != nil {
		return err
	}
	if err = scanRows(db, `select rowid, action_fk, testPlan_fk from TestPlanRuns order by rowid`, func(s scanner) error {
		var id, action, plan int64
		if err := s.Scan(&id, &action, &plan); err != nil {
			return err
		}
		b.planRuns = append(b.planRuns, xcPlanRun{rowID: id, actionFk: action, testPlanFk: plan})
		return nil
	}); err != nil {
		return err
	}
	if err = scanRows(db, `select rowid, testPlanRun_fk, testable_fk from TestableRuns`, func(s scanner) error {
		var id, planRun, testable int64
		if err := s.Scan(&id, nullable(&planRun), nullable(&testable)); err != nil {
			return err
		}
		b.tableRuns[id] = &xcTestableRun{rowID: id, planRunFk: planRun, testableFk: testable}
		return nil
	}); err != nil {
		return err
	}
	if err = scanRows(db, `select rowid, parentSuiteRun_fk, testSuite_fk, testableRun_fk from TestSuiteRuns`, func(s scanner) error {
		var id, parent, suite, tableRun int64
		if err := s.Scan(&id, nullable(&parent), nullable(&suite), nullable(&tableRun)); err != nil {
			return err
		}
		b.suiteRuns[id] = &xcSuiteRun{rowID: id, parentFk: parent, suiteFk: suite, testableRunFk: tableRun}
		return nil
	}); err != nil {
		return err
	}
	if err = scanRows(db, `select rowid, testCase_fk, testSuiteRun_fk, result, duration, repetitionPolicy_fk, skipNotice_fk from TestCaseRuns order by rowid`, func(s scanner) error {
		var r xcCaseRun
		var result sql.NullString
		var dur sql.NullFloat64
		if err := s.Scan(&r.rowID, nullable(&r.testCaseFk), nullable(&r.testSuiteRunFk), &result, &dur, nullable(&r.repetitionFk), nullable(&r.skipNoticeFk)); err != nil {
			return err
		}
		r.result = result.String
		if dur.Valid {
			r.duration, r.hasDuration = dur.Float64, true
		}
		b.caseRuns = append(b.caseRuns, r)
		return nil
	}); err != nil {
		return err
	}
	// Activities: load flat (orderInParent rides along for sibling
	// order — the legacy document order the oracle iterates; map order
	// must never leak through), then link children in parent order.
	if err = scanRows(db, `select rowid, parent_fk, title, activityType, startTime, finishTime, failureIDs, expectedFailureIDs, testCaseRun_fk, orderInParent from Activities order by rowid`, func(s scanner) error {
		var a xcActivity
		var parent, runFk, orderHint int64
		var title, typ, failIDs, expIDs sql.NullString
		var start, finish sql.NullFloat64
		if err := s.Scan(&a.rowID, nullable(&parent), &title, &typ, &start, &finish, &failIDs, &expIDs, nullable(&runFk), nullable(&orderHint)); err != nil {
			return err
		}
		a.parentFk, a.testCaseRunFk, a.orderHint = parent, runFk, orderHint
		a.title, a.activityType = title.String, typ.String
		if start.Valid {
			a.startTime, a.hasStart = start.Float64, true
		}
		if finish.Valid {
			a.finishTime, a.hasFinish = finish.Float64, true
		}
		a.failureIDs = splitIDList(failIDs.String)
		a.expectedFailIDs = splitIDList(expIDs.String)
		b.activities[a.rowID] = &a
		return nil
	}); err != nil {
		return err
	}
	for _, a := range b.activities {
		if p, ok := b.activities[a.parentFk]; ok && a.parentFk != 0 {
			p.children = append(p.children, a)
		}
	}
	for _, a := range b.activities {
		sort.SliceStable(a.children, func(i, j int) bool {
			if a.children[i].orderHint != a.children[j].orderHint {
				return a.children[i].orderHint < a.children[j].orderHint
			}
			return a.children[i].rowID < a.children[j].rowID
		})
	}
	return nil
}

func (b *xcBundle) loadFailures(db *sql.DB) error {
	var err error
	if err = scanRows(db, `select rowid, uuid, issueType, compactDescription, timestamp, isTopLevel, sourceCodeContext_fk, testCaseRun_fk from TestIssues`, func(s scanner) error {
		var i xcIssue
		var uuid, typ, desc sql.NullString
		var ts sql.NullFloat64
		var top sql.NullInt64
		var ctx int64
		if err := s.Scan(&i.rowID, &uuid, &typ, &desc, &ts, &top, nullable(&ctx), nullable(&i.testCaseRunFk)); err != nil {
			return err
		}
		i.uuid, i.issueType, i.compactDescription = uuid.String, typ.String, desc.String
		if ts.Valid {
			i.timestamp, i.hasTimestamp = ts.Float64, true
		}
		i.isTopLevel = top.Valid && top.Int64 != 0
		i.sourceCtxFk = ctx
		b.issues[i.rowID] = &i
		if i.uuid != "" {
			b.byUUID[i.uuid] = &i
		}
		return nil
	}); err != nil {
		return err
	}
	if err = scanRows(db, `select rowid, uuid, failureReason, isTopLevelFailure, issue_fk, testCaseRun_fk from ExpectedFailures`, func(s scanner) error {
		var e xcExpectedFailure
		var uuid, reason sql.NullString
		var top sql.NullInt64
		if err := s.Scan(&e.rowID, &uuid, &reason, &top, nullable(&e.issueFk), nullable(&e.testCaseRunFk)); err != nil {
			return err
		}
		e.uuid, e.failureReason = uuid.String, reason.String
		e.isTopLevel = top.Valid && top.Int64 != 0
		b.expected = append(b.expected, e)
		return nil
	}); err != nil {
		return err
	}
	// Symbolicated traces per source context.
	if err = b.loadTraces(db); err != nil {
		return err
	}
	return nil
}

// loadTraces pre-renders each SourceCodeContext's frames to the oracle's
// trace shape: "symbol at file:line" / "At file:line" / "In symbol"
// (compiler-generated frames dropped), newline-joined.
func (b *xcBundle) loadTraces(db *sql.DB) error {
	// frame → symbol/location data in one pass over the join. Frames
	// WITHOUT symbolInfo produce NOTHING (the oracle drops them —
	// convertStackTrace maps over symbolInfo only); the location is
	// the SYMBOLINFO's own (si.location_fk), never the context's.
	type frame struct {
		ctxID   int64
		symbol  string
		file    string
		line    int64
		hasLine bool
	}
	byCtx := map[int64][]frame{}
	err := scanRows(db, `
		select f.context_fk, si.symbolName, loc.filePath, loc.lineNumber
		from SourceCodeFrames f
		left join SourceCodeSymbolInfos si on si.rowid = f.symbolInfo_fk
		left join SourceCodeLocations loc on loc.rowid = si.location_fk
		order by f.context_fk, f.orderInContainer`, func(s scanner) error {
		var ctx int64
		var sym, file sql.NullString
		var line sql.NullInt64
		if err := s.Scan(nullable(&ctx), &sym, &file, &line); err != nil {
			return err
		}
		if !sym.Valid && !file.Valid {
			return nil // no symbolInfo: the frame is dropped
		}
		f := frame{ctxID: ctx, symbol: sym.String, file: file.String}
		if line.Valid {
			f.line, f.hasLine = line.Int64, true
		}
		byCtx[ctx] = append(byCtx[ctx], f)
		return nil
	})
	if err != nil {
		return err
	}
	for ctx, frames := range byCtx {
		var lines []string
		for _, f := range frames {
			if l, ok := convertTraceLine(f.symbol, f.file, f.line, f.hasLine); ok {
				lines = append(lines, l)
			}
		}
		b.traces[ctx] = strings.Join(lines, "\n")
	}
	return nil
}

func (b *xcBundle) loadExtras(db *sql.DB) error {
	var err error
	if err = scanRows(db, `select rowid, name, timestamp, uniformTypeIdentifier, xcResultKitPayloadRefId, filenameOverride, uuid, activity_fk, testIssue_fk from Attachments`, func(s scanner) error {
		var a xcAttachment
		var name, uti, ref, fname, uuid sql.NullString
		var ts sql.NullFloat64
		if err := s.Scan(&a.rowID, &name, &ts, &uti, &ref, &fname, &uuid, nullable(&a.activityFk), nullable(&a.testIssueFk)); err != nil {
			return err
		}
		a.name, a.hasName = name.String, name.Valid
		if ts.Valid {
			a.timestamp, a.hasTimestamp = ts.Float64, true
		}
		a.uti, a.payloadRef, a.filename, a.uuid = uti.String, ref.String, fname.String, uuid.String
		switch {
		case a.activityFk != 0:
			b.attachByActivity[a.activityFk] = append(b.attachByActivity[a.activityFk], a)
		case a.testIssueFk != 0:
			b.attachByIssue[a.testIssueFk] = append(b.attachByIssue[a.testIssueFk], a)
		}
		return nil
	}); err != nil {
		return err
	}
	if err = scanRows(db, `select rowid, message, fileName, lineNumber from SkipNotices`, func(s scanner) error {
		var id int64
		var msg, file sql.NullString
		var line sql.NullInt64
		if err := s.Scan(&id, &msg, &file, &line); err != nil {
			return err
		}
		n := &xcSkipNotice{message: msg.String, fileName: file.String}
		if line.Valid {
			n.lineNumber, n.hasLine = line.Int64, true
		}
		b.skipNotices[id] = n
		return nil
	}); err != nil {
		return err
	}
	if err = scanRows(db, `select rowid, repetition, totalRepetitions from RepetitionPolicies`, func(s scanner) error {
		var r xcRepetition
		if err := s.Scan(&r.rowID, &r.repetition, &r.total); err != nil {
			return err
		}
		b.repetitions[r.rowID] = &r
		return nil
	}); err != nil {
		return err
	}
	if err = scanRows(db, `select testCaseRun_fk, parameter_fk, testValue_fk from Arguments order by testCaseRun_fk, orderInTestCaseRun, rowid`, func(s scanner) error {
		var run, param, value int64
		if err := s.Scan(nullable(&run), nullable(&param), &value); err != nil {
			return err
		}
		if run == 0 {
			return nil
		}
		b.arguments[run] = append(b.arguments[run], xcArgument{parameterFk: param, testValueFk: value})
		return nil
	}); err != nil {
		return err
	}
	if err = scanRows(db, `select rowid, name, label from Parameters`, func(s scanner) error {
		var id int64
		var name, label sql.NullString
		if err := s.Scan(&id, &name, &label); err != nil {
			return err
		}
		b.parameters[id] = &xcParameter{name: name.String, label: label.String}
		return nil
	}); err != nil {
		return err
	}
	if err = scanRows(db, `select rowid, description from TestValues`, func(s scanner) error {
		var id int64
		var desc sql.NullString
		if err := s.Scan(&id, &desc); err != nil {
			return err
		}
		b.testValues[id] = desc.String
		return nil
	}); err != nil {
		return err
	}
	if err = scanRows(db, `select testCase_fk, name from TestTags`, func(s scanner) error {
		var c int64
		var name sql.NullString
		if err := s.Scan(nullable(&c), &name); err != nil {
			return err
		}
		if c != 0 && name.Valid {
			b.tagsByCase[c] = append(b.tagsByCase[c], name.String)
		}
		return nil
	}); err != nil {
		return err
	}
	return scanRows(db, `select testCase_fk, identifier, title, url from IssueTrackingMetadata`, func(s scanner) error {
		var c int64
		var id, title, url sql.NullString
		if err := s.Scan(nullable(&c), &id, &title, &url); err != nil {
			return err
		}
		if c != 0 {
			b.trackedByCase[c] = append(b.trackedByCase[c], xcTrackedIssue{identifier: id.String, title: title.String, url: url.String})
		}
		return nil
	})
}

// --- helpers ------------------------------------------------------------------------

type scanner = interface{ Scan(...any) error }

func scanRows(db *sql.DB, query string, fn func(scanner) error) error {
	rows, err := db.QueryContext(context.Background(), query)
	if err != nil {
		return fmt.Errorf("xcresult: load: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		if err := fn(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

// nullable scans a nullable integer FK into an int64 (0 = none).
func nullable(dst *int64) sql.Scanner { return &nullInt{dst: dst} }

type nullInt struct{ dst *int64 }

func (n *nullInt) Scan(v any) error {
	switch t := v.(type) {
	case nil:
		*n.dst = 0
	case int64:
		*n.dst = t
	default:
		return fmt.Errorf("xcresult: unexpected FK value %v", v)
	}
	return nil
}

func nn(v sql.NullInt64) int64 {
	if v.Valid {
		return v.Int64
	}
	return 0
}

// splitIDList splits the ':'-joined activity failure id lists.
func splitIDList(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ":")
	out := parts[:0]
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// bundleRel renders the bundle's path relative to a source root,
// slash-separated (identity input for deterministic uuids).
func bundleRel(root, bundleDir string) string {
	rel, err := filepath.Rel(root, bundleDir)
	if err != nil {
		return filepath.Base(bundleDir)
	}
	return filepath.ToSlash(rel)
}
