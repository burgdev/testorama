// Integration tests for the grouped results tree API (add-ui-refactor
// D5/D7): suite/behaviors/package/file/label groupings, lazy one-level
// expansion, per-node counts + verdict mix, RSQL filter interplay, and the
// children cap with the truncated flag — against a seeded multi-suite
// fixture through the real ingest lane.
package server_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// treeFixture builds a multi-suite allure2 result set: two suites under a
// Web parent (one with a subSuite-less sibling), an API branch, a CLI
// result with no suite labels at all, plus behaviors (epic/feature/story)
// and custom labels (severity/owner) and a retry pair (the later attempt
// is the latest the tree shows).
func treeFixture(t *testing.T) map[string][]byte {
	t.Helper()
	mk := func(file, uuid, hist, name, status string, labels [][2]string, params [][2]string) string {
		var b []byte
		b = append(b, `{"uuid":"`+uuid+`","historyId":"`+hist+`","name":"`+name+
			`","fullName":"`+name+`","status":"`+status+`","stage":"finished","start":1000,"stop":2000,"labels":[`...)
		for i, l := range labels {
			if i > 0 {
				b = append(b, ',')
			}
			b = append(b, `{"name":"`+l[0]+`","value":"`+l[1]+`"}`...)
		}
		b = append(b, `],"parameters":[`...)
		for i, p := range params {
			if i > 0 {
				b = append(b, ',')
			}
			b = append(b, `{"name":"`+p[0]+`","value":"`+p[1]+`"}`...)
		}
		b = append(b, `]}`...)
		return string(b)
	}
	suite := func(parent, s, sub string) [][2]string {
		var out [][2]string
		if parent != "" {
			out = append(out, [2]string{"parentSuite", parent})
		}
		if s != "" {
			out = append(out, [2]string{"suite", s})
		}
		if sub != "" {
			out = append(out, [2]string{"subSuite", sub})
		}
		return out
	}
	return map[string][]byte{
		"a-web-auth-login-pass-result.json": []byte(mk("a", "u-a", "hist-login", "login ok", "passed",
			append(suite("Web", "Auth", "Login"), [2]string{"epic", "auth"}, [2]string{"feature", "signin"},
				[2]string{"story", "user"}, [2]string{"severity", "critical"}, [2]string{"owner", "alice"}),
			[][2]string{{"browser", "chrome"}})),
		// Same case (hist-login): later seq wins latest — the tree shows ONE
		// leaf (this failed retry), the passed attempt is retry context.
		"z-web-auth-login-retry-result.json": []byte(mk("z", "u-z", "hist-login", "login retry", "failed",
			append(suite("Web", "Auth", "Login"), [2]string{"epic", "auth"}, [2]string{"feature", "signin"},
				[2]string{"story", "user"}, [2]string{"severity", "critical"}, [2]string{"owner", "alice"}),
			[][2]string{{"browser", "firefox"}})),
		"b-web-auth-logout-result.json": []byte(mk("b", "u-b", "hist-logout", "logout", "passed",
			append(suite("Web", "Auth", "Logout"), [2]string{"epic", "auth"}, [2]string{"feature", "signin"},
				[2]string{"story", "user"}, [2]string{"severity", "critical"}, [2]string{"owner", "alice"}),
			[][2]string{{"browser", "chrome"}})),
		"c-web-shop-checkout-result.json": []byte(mk("c", "u-c", "hist-checkout", "checkout", "failed",
			append(suite("Web", "Shop", ""), [2]string{"epic", "payments"}, [2]string{"feature", "checkout"},
				[2]string{"severity", "blocker"}, [2]string{"owner", "bob"}), nil)),
		"d-web-shop-cart-result.json": []byte(mk("d", "u-d", "hist-cart", "cart", "skipped",
			append(suite("Web", "Shop", ""), [2]string{"epic", "payments"}, [2]string{"feature", "browse"},
				[2]string{"severity", "minor"}, [2]string{"owner", "bob"}), nil)),
		"e-api-users-list-result.json": []byte(mk("e", "u-e", "hist-users", "list users", "passed",
			append(suite("API", "Users", ""), [2]string{"epic", "api"}, [2]string{"severity", "critical"},
				[2]string{"owner", "carol"}), nil)),
		"f-cli-plain-result.json": []byte(mk("f", "u-f", "hist-cli", "plain cli", "broken", nil, nil)),
	}
}

// seedTree ingests the fixture and returns the testRun id.
func seedTree(t *testing.T, e *env, project, ref string) string {
	t.Helper()
	resp, body := e.postMultipart(t, "/api/v1/projects/"+project+"/uploads",
		treeFixture(t), map[string]string{"X-Testrun-Ref": ref})
	if resp.StatusCode != 200 {
		t.Fatalf("seed upload: status %d body %v", resp.StatusCode, body)
	}
	id, _ := body["testrunId"].(string)
	if id == "" {
		t.Fatalf("no testRunId in %v", body)
	}
	return id
}

type treeCounters struct {
	Total   int64 `json:"total"`
	Passed  int64 `json:"passed"`
	Failed  int64 `json:"failed"`
	Broken  int64 `json:"broken"`
	Skipped int64 `json:"skipped"`
	Unknown int64 `json:"unknown"`
	Flaky   int64 `json:"flaky"`
}

type treeNode struct {
	Type       string       `json:"type"`
	Key        string       `json:"key"`
	Name       string       `json:"name"`
	Path       string       `json:"path"`
	Counters   treeCounters `json:"counters"`
	Expandable bool         `json:"expandable"`
	Result     *struct {
		ID     string `json:"id"`
		Status string `json:"status"`
		Name   string `json:"name"`
	} `json:"result"`
}

type treeResp struct {
	GroupBy       string     `json:"groupBy"`
	Levels        []string   `json:"levels"`
	Node          string     `json:"node"`
	NodeName      string     `json:"nodeName"`
	Children      []treeNode `json:"children"`
	Truncated     bool       `json:"truncated"`
	TotalChildren int        `json:"totalChildren"`
	Results       int64      `json:"results"`
}

func getTree(t *testing.T, e *env, path string) (int, treeResp) {
	t.Helper()
	resp, err := e.client.Get(e.ts.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var env struct {
		Data treeResp `json:"data"`
	}
	if resp.StatusCode == 200 {
		if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
			t.Fatalf("decode tree: %v", err)
		}
	}
	return resp.StatusCode, env.Data
}

func findNode(nodes []treeNode, name string) *treeNode {
	for i := range nodes {
		if nodes[i].Name == name {
			return &nodes[i]
		}
	}
	return nil
}

func TestResultsTreeSuiteGrouping(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedTree(t, e, "tree", "run-1")
	base := "/api/v1/projects/tree/testruns/" + id + "/results/tree"

	// Root: parentSuite-level group summaries + the label-less CLI result
	// AS A ROOT LEAF (the unknown-skip law: no "Unknown suite" node —
	// a result with no levels attaches to the root, like upstream's
	// root.leaves).
	status, root := getTree(t, e, base+"?group_by=suite")
	if status != 200 {
		t.Fatalf("tree status = %d", status)
	}
	if len(root.Levels) != 3 || root.Levels[0] != "parentSuite" {
		t.Errorf("levels = %v", root.Levels)
	}
	if len(root.Children) != 3 {
		t.Fatalf("root children = %d (%+v), want API, Web groups + the CLI leaf", len(root.Children), root.Children)
	}
	if root.Children[0].Name != "API" || root.Children[1].Name != "Web" {
		t.Errorf("group order = %s, %s; want API, Web (key asc)", root.Children[0].Name, root.Children[1].Name)
	}
	for _, c := range root.Children[:2] {
		if c.Type != "group" || !c.Expandable || c.Result != nil {
			t.Errorf("group child %s: type=%s expandable=%v result=%v — must be a lazy group", c.Name, c.Type, c.Expandable, c.Result)
		}
	}
	cli := root.Children[2]
	if cli.Type != "result" || cli.Result == nil || cli.Result.Name != "plain cli" {
		t.Errorf("root leaf = %+v, want the label-less CLI result", cli)
	}
	web := findNode(root.Children, "Web")
	if web == nil || web.Counters.Total != 4 || web.Counters.Failed != 2 || web.Counters.Passed != 1 || web.Counters.Skipped != 1 {
		t.Errorf("Web counters = %+v, want total=4 failed=2 passed=1 skipped=1 (retry folded, latest only)", web.Counters)
	}
	if root.Results != 6 {
		t.Errorf("root results = %d, want 6 latest attempts", root.Results)
	}

	// Expand Web → its suites (path token from the root response).
	status, webNode := getTree(t, e, base+"?group_by=suite&node="+url.QueryEscape(web.Path))
	if status != 200 || webNode.NodeName != "Web" {
		t.Fatalf("expand Web: status=%d node=%+v", status, webNode)
	}
	if len(webNode.Children) != 2 {
		t.Fatalf("Web suites = %d, want Auth + Shop", len(webNode.Children))
	}
	auth, shop := webNode.Children[0], webNode.Children[1]
	if auth.Name != "Auth" || auth.Path != "Web/Auth" {
		t.Errorf("Auth node = %+v", auth)
	}
	if auth.Counters.Total != 2 || auth.Counters.Failed != 1 || auth.Counters.Passed != 1 {
		t.Errorf("Auth counters = %+v, want total=2 failed=1 passed=1", auth.Counters)
	}
	if shop.Counters.Total != 2 || shop.Counters.Failed != 1 || shop.Counters.Skipped != 1 {
		t.Errorf("Shop counters = %+v", shop.Counters)
	}

	// Expand Web/Auth → subSuites (Logout's subSuite label present; Login's too).
	status, authNode := getTree(t, e, base+"?group_by=suite&node="+url.QueryEscape(auth.Path))
	if status != 200 || len(authNode.Children) != 2 {
		t.Fatalf("expand Auth: status=%d children=%+v", status, authNode.Children)
	}
	// Expand Web/Shop → its results directly: subSuite absent on both —
	// the nearest known ancestor (Shop) bears the leaves (the skip law).
	status, shopNode := getTree(t, e, base+"?group_by=suite&node="+url.QueryEscape(shop.Path))
	if status != 200 {
		t.Fatalf("expand Shop: status=%d", status)
	}
	if len(shopNode.Children) != 2 || shopNode.Children[0].Type != "result" || shopNode.Children[1].Type != "result" {
		t.Errorf("Shop children = %+v, want checkout+cart result leaves (no Unknown story)", shopNode.Children)
	}

	// Leaf level: results only, retry excluded (latest attempt shown).
	login := findNode(authNode.Children, "Login")
	if login == nil {
		t.Fatalf("no Login subSuite: %+v", authNode.Children)
	}
	status, leaf := getTree(t, e, base+"?group_by=suite&node="+url.QueryEscape(login.Path))
	if status != 200 {
		t.Fatalf("expand Login: status=%d", status)
	}
	if len(leaf.Children) != 1 || leaf.Children[0].Type != "result" || leaf.Children[0].Result.Status != "failed" {
		t.Fatalf("Login leaves = %+v, want ONE result leaf (the latest failed retry)", leaf.Children)
	}
	if leaf.Children[0].Expandable {
		t.Error("result leaves must not be expandable")
	}
}

func TestResultsTreeAlternateGroupers(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedTree(t, e, "tree", "run-2")
	base := "/api/v1/projects/tree/testruns/" + id + "/results/tree"

	// behaviors: epic → feature → story.
	status, beh := getTree(t, e, base+"?group_by=behaviors")
	if status != 200 || len(beh.Levels) != 3 || beh.Levels[0] != "epic" {
		t.Fatalf("behaviors root: status=%d levels=%v", status, beh.Levels)
	}
	// epics: api, auth, payments groups + the label-less CLI leaf — no
	// "Unknown epic" (the skip law).
	if len(beh.Children) != 4 {
		t.Fatalf("epics = %+v", beh.Children)
	}
	if beh.Children[3].Type != "result" || beh.Children[3].Result.Name != "plain cli" {
		t.Errorf("last child = %+v, want the CLI result leaf at the root", beh.Children[3])
	}
	status, authEpic := getTree(t, e, base+"?group_by=behaviors&node="+url.QueryEscape(findNode(beh.Children, "auth").Path))
	if status != 200 || len(authEpic.Children) != 1 || authEpic.Children[0].Name != "signin" {
		t.Fatalf("auth features = %+v", authEpic.Children)
	}
	// payments epic: features checkout + browse, both story-less — the
	// results attach to their feature (nearest known ancestor).
	status, payEpic := getTree(t, e, base+"?group_by=behaviors&node="+url.QueryEscape(findNode(beh.Children, "payments").Path))
	if status != 200 || len(payEpic.Children) != 2 {
		t.Fatalf("payments features = %+v", payEpic.Children)
	}
	status, checkout := getTree(t, e, base+"?group_by=behaviors&node="+url.QueryEscape(findNode(payEpic.Children, "checkout").Path))
	if status != 200 || len(checkout.Children) != 1 || checkout.Children[0].Type != "result" {
		t.Fatalf("checkout children = %+v, want its result leaf directly", checkout.Children)
	}

	// package: every result lacks the label → all six land at the root as
	// leaves (upstream: parentGroups stays [root] when every layer drops).
	status, pkg := getTree(t, e, base+"?group_by=package")
	if status != 200 || len(pkg.Children) != 6 {
		t.Fatalf("package root = %d children (%+v), want 6 leaves", len(pkg.Children), pkg.Children)
	}
	for _, c := range pkg.Children {
		if c.Type != "result" {
			t.Errorf("package child %+v must be a result leaf", c)
		}
	}

	// file: the case's source file name (latest attempts only).
	status, file := getTree(t, e, base+"?group_by=file")
	if status != 200 {
		t.Fatalf("file root: status=%d", status)
	}
	// Latest attempts: z (retry wins over a), b, c, d, e, f → 6 file groups.
	if len(file.Children) != 6 {
		t.Fatalf("file groups = %d (%+v), want 6", len(file.Children), file.Children)
	}
	if n := findNode(file.Children, "z-web-auth-login-retry-result.json"); n == nil || n.Counters.Total != 1 {
		t.Errorf("file group z = %+v", n)
	}
	if findNode(file.Children, "a-web-auth-login-pass-result.json") != nil {
		t.Error("non-latest attempt's file must not appear in the tree")
	}

	// Any label key (Allure-3-style flexible grouping).
	status, sev := getTree(t, e, base+"?group_by=severity")
	if status != 200 {
		t.Fatalf("severity root: status=%d", status)
	}
	// blocker(1), critical(3), minor(1) groups + the severity-less CLI
	// leaf at the root — critical counts z,b,e.
	if len(sev.Children) != 4 {
		t.Fatalf("severity groups = %+v", sev.Children)
	}
	if n := findNode(sev.Children, "critical"); n == nil || n.Counters.Total != 3 || n.Counters.Failed != 1 || n.Counters.Passed != 2 {
		t.Errorf("critical = %+v, want total=3 failed=1 passed=2", n)
	}
	if sev.Children[3].Type != "result" {
		t.Errorf("last severity child = %+v, want the CLI leaf", sev.Children[3])
	}

	// owner: alice(2), bob(2), carol(1) + the owner-less CLI leaf.
	status, own := getTree(t, e, base+"?group_by=owner")
	if status != 200 || len(own.Children) != 4 {
		t.Fatalf("owner groups = %+v", own.Children)
	}
	if n := findNode(own.Children, "alice"); n == nil || n.Counters.Total != 2 {
		t.Errorf("alice = %+v", n)
	}
}

func TestResultsTreeFilterInterplay(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedTree(t, e, "tree", "run-3")
	base := "/api/v1/projects/tree/testruns/" + id + "/results/tree"

	// filter=status==failed: only the two failed latest attempts remain.
	status, root := getTree(t, e, base+"?group_by=suite&filter="+url.QueryEscape("status==failed"))
	if status != 200 {
		t.Fatalf("filtered root: status=%d", status)
	}
	if len(root.Children) != 1 || root.Children[0].Name != "Web" {
		t.Fatalf("filtered root children = %+v, want only Web", root.Children)
	}
	if root.Results != 2 || root.Children[0].Counters.Total != 2 {
		t.Errorf("filtered counts: results=%d web=%+v", root.Results, root.Children[0].Counters)
	}
	status, web := getTree(t, e, base+"?group_by=suite&filter="+url.QueryEscape("status==failed")+
		"&node="+url.QueryEscape(root.Children[0].Path))
	if status != 200 || len(web.Children) != 2 {
		t.Fatalf("filtered Web suites = %+v", web.Children)
	}

	// A node whose group no longer matches the filter is a miss (404) —
	// the client refetches the root when its filter moves.
	status, _ = getTree(t, e, base+"?group_by=suite&filter="+url.QueryEscape("status==failed")+
		"&node="+url.QueryEscape("API"))
	if status != 404 {
		t.Errorf("filtered-away node = %d, want 404", status)
	}

	// label-agnostic filters still work (duration, name).
	status, dur := getTree(t, e, base+"?group_by=owner&filter="+url.QueryEscape("duration=lt=5000"))
	if status != 200 || dur.Results != 6 {
		t.Errorf("duration filter tree = %d results=%d", status, dur.Results)
	}
}

func TestResultsTreeCapAndMisses(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedTree(t, e, "tree", "run-4")
	base := "/api/v1/projects/tree/testruns/" + id + "/results/tree"

	// Children cap: severity has 4 groups; limit=2 caps with the flag.
	status, capped := getTree(t, e, base+"?group_by=severity&limit=2")
	if status != 200 || len(capped.Children) != 2 || !capped.Truncated || capped.TotalChildren != 4 {
		t.Fatalf("capped = children:%d truncated:%v total:%d", len(capped.Children), capped.Truncated, capped.TotalChildren)
	}

	// Parameter errors.
	for _, q := range []string{
		"",                     // group_by required
		"group_by=suite&node=", // fine (root) — not an error, checked below
	} {
		if q == "group_by=suite&node=" {
			continue
		}
		if status, _ := getTree(t, e, base+"?"+q); status != 400 {
			t.Errorf("?%s = %d, want 400", q, status)
		}
	}
	// Malformed node (dangling escape) and too-deep node.
	if status, _ := getTree(t, e, base+"?group_by=owner&node=a%5C"); status != 400 {
		t.Errorf("malformed node = %d, want 400", status)
	}
	if status, _ := getTree(t, e, base+"?group_by=owner&node=a%2Fb%2Fc"); status != 400 {
		t.Errorf("too-deep node = %d, want 400", status)
	}
	// Unknown group value under a real grouping.
	if status, _ := getTree(t, e, base+"?group_by=owner&node=nobody"); status != 404 {
		t.Errorf("unknown node = %d, want 404", status)
	}
	// Unknown testRun: the clean 404.
	if status, _ := getTree(t, e, "/api/v1/projects/tree/testruns/nosuchrun/results/tree?group_by=suite"); status != 404 {
		t.Errorf("unknown testRun = %d, want 404", status)
	}

	// The bare results list still answers (route precedence: the literal
	// tree path wins over nothing — no {result} wildcard at this depth).
	resp, err := e.client.Get(e.ts.URL + "/api/v1/projects/tree/testruns/" + id + "/results?limit=3")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Errorf("results list after tree route = %d", resp.StatusCode)
	}
}

// missingIntermediateFixture is the unknown-skip conformance fixture
// (add-grouping-settings task 2.2): results whose intermediate labels
// are missing in every shape — full chain (control), deepest-only,
// middle-only, middle-missing-deepest-present, single level, none —
// across the suite/behaviors composites, package, and custom labels.
func missingIntermediateFixture(t *testing.T) map[string][]byte {
	t.Helper()
	mk := treeResultJSON(t)
	return map[string][]byte{
		// control: every level present on both composites + package/severity
		"a-full-result.json": []byte(mk("u-a", "full chain", "passed",
			[][2]string{{"parentSuite", "P"}, {"suite", "S"}, {"subSuite", "Sub"},
				{"epic", "E"}, {"feature", "F"}, {"story", "T"},
				{"package", "com.full"}, {"severity", "critical"}})),
		// story only: no epic, no feature (behaviors depth 2 without 0/1)
		"b-story-only-result.json": []byte(mk("u-b", "story only", "failed",
			[][2]string{{"story", "T"}})),
		// feature only (behaviors depth 1 without 0/2)
		"c-feature-only-result.json": []byte(mk("u-c", "feature only", "passed",
			[][2]string{{"feature", "F"}})),
		// epic + story, feature missing (the true middle-missing case)
		"d-epic-story-result.json": []byte(mk("u-d", "epic story", "broken",
			[][2]string{{"epic", "E"}, {"story", "T"}})),
		// subSuite only: no parentSuite, no suite (suites depth 2 without 0/1)
		"e-subsuite-only-result.json": []byte(mk("u-e", "subSuite only", "passed",
			[][2]string{{"subSuite", "Sub"}})),
		// suite only
		"f-suite-only-result.json": []byte(mk("u-f", "suite only", "passed",
			[][2]string{{"suite", "S"}})),
		// parentSuite + subSuite, suite missing (the middle-missing suites case)
		"g-parent-subsuite-result.json": []byte(mk("u-g", "parent subSuite", "failed",
			[][2]string{{"parentSuite", "P"}, {"subSuite", "Sub"}})),
		// no labels at all
		"h-bare-result.json": []byte(mk("u-h", "bare", "skipped", nil)),
	}
}

// walkTreeLevel fetches one node and recurses into its groups.
func walkTreeLevel(t *testing.T, e *env, base, groupBy, node string, seen *[]treeNode, depth int) treeResp {
	t.Helper()
	q := base + "?group_by=" + groupBy
	if node != "" {
		q += "&node=" + url.QueryEscape(node)
	}
	status, res := getTree(t, e, q)
	if status != 200 {
		t.Fatalf("walk %s node=%q: status %d", groupBy, node, status)
	}
	*seen = append(*seen, res.Children...)
	if depth < 4 {
		for _, c := range res.Children {
			if c.Type == "group" && c.Expandable {
				walkTreeLevel(t, e, base, groupBy, c.Path, seen, depth+1)
			}
		}
	}
	return res
}

// TestResultsTreeUnknownLevelsNeverRender is the zero-unknown
// conformance walk (add-grouping-settings task 2.2, the user's law: "Do
// not show levels which are unknown"): the missing-intermediate fixture
// under EVERY grouping kind — no node named "unknown" (any casing), no
// empty-key groups, every result reachable, and nearest-known-ancestor
// attachment pinned on the sharpest cases.
func TestResultsTreeUnknownLevelsNeverRender(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	resp, body := e.postMultipart(t, "/api/v1/projects/tree/uploads",
		missingIntermediateFixture(t), map[string]string{"X-Testrun-Ref": "conformance-run"})
	if resp.StatusCode != 200 {
		t.Fatalf("seed upload: status %d body %v", resp.StatusCode, body)
	}
	id, _ := body["testrunId"].(string)
	base := "/api/v1/projects/tree/testruns/" + id + "/results/tree"

	// every grouping kind: the two composites, package (absent on all but
	// the control), file (present on all), and a custom label key.
	for _, gb := range []string{"suite", "behaviors", "package", "file", "severity"} {
		var seen []treeNode
		root := walkTreeLevel(t, e, base, gb, "", &seen, 0)
		if root.Results != 8 {
			t.Errorf("%s: root results = %d, want 8", gb, root.Results)
		}
		leaves := 0
		for _, n := range seen {
			if strings.Contains(strings.ToLower(n.Name), "unknown") {
				t.Errorf("%s: unknown-named node %q (key=%q) — the skip law forbids it", gb, n.Name, n.Key)
			}
			if n.Type == "group" && n.Key == "" {
				t.Errorf("%s: empty-key group %q", gb, n.Name)
			}
			if n.Type == "result" {
				leaves++
			}
		}
		if leaves != 8 {
			t.Errorf("%s: %d result leaves reachable, want 8 (every result attaches somewhere)", gb, leaves)
		}
	}

	// Nearest-known-ancestor attachment, pinned on the sharpest cases:
	// behaviors — the story-only result nests under a ROOT group "T"
	// (its story value IS its nearest known level).
	status, beh := getTree(t, e, base+"?group_by=behaviors")
	if status != 200 {
		t.Fatalf("behaviors root: %d", status)
	}
	if n := findNode(beh.Children, "T"); n == nil || n.Type != "group" {
		t.Errorf("behaviors root lacks the story-only T group: %+v", beh.Children)
	} else {
		status, tGroup := getTree(t, e, base+"?group_by=behaviors&node="+url.QueryEscape(n.Path))
		if status != 200 || len(tGroup.Children) != 1 || tGroup.Children[0].Type != "result" || tGroup.Children[0].Result.Name != "story only" {
			t.Errorf("T group children = %+v (status %d) — the story-only result attaches at its story value", tGroup.Children, status)
		}
	}
	// the epic+story (feature-missing) result chains E → T with NO
	// feature level synthesized between them
	if n := findNode(beh.Children, "E"); n == nil {
		t.Fatalf("behaviors root lacks E: %+v", beh.Children)
	} else {
		status, eGroup := getTree(t, e, base+"?group_by=behaviors&node="+url.QueryEscape(n.Path))
		if status != 200 || len(eGroup.Children) != 2 {
			t.Fatalf("E children = %+v (status %d), want F + T groups", eGroup.Children, status)
		}
		tNode := findNode(eGroup.Children, "T")
		if tNode == nil {
			t.Fatalf("E children lack T (the feature-missing result's story): %+v", eGroup.Children)
		}
		status, etGroup := getTree(t, e, base+"?group_by=behaviors&node="+url.QueryEscape(tNode.Path))
		if status != 200 || len(etGroup.Children) != 1 || etGroup.Children[0].Type != "result" || etGroup.Children[0].Result.Name != "epic story" {
			t.Errorf("E/T children = %+v (status %d) — the feature-missing result nests directly", etGroup.Children, status)
		}
	}
	// suites — the parent+subSuite (middle-missing) result chains under
	// P → Sub with no synthesized suite level between them.
	status, suiteRoot := getTree(t, e, base+"?group_by=suite")
	if status != 200 {
		t.Fatalf("suite root: %d", status)
	}
	p := findNode(suiteRoot.Children, "P")
	if p == nil {
		t.Fatalf("suite root lacks P: %+v", suiteRoot.Children)
	}
	status, pNode := getTree(t, e, base+"?group_by=suite&node="+url.QueryEscape(p.Path))
	if status != 200 || len(pNode.Children) != 2 {
		t.Fatalf("P children = %+v (status %d), want Sub + S groups", pNode.Children, status)
	}
	sub := findNode(pNode.Children, "Sub")
	if sub == nil {
		t.Fatalf("P children lack Sub: %+v", pNode.Children)
	}
	status, subNode := getTree(t, e, base+"?group_by=suite&node="+url.QueryEscape(sub.Path))
	if status != 200 || len(subNode.Children) != 1 || subNode.Children[0].Type != "result" || subNode.Children[0].Result.Name != "parent subSuite" {
		t.Errorf("P/Sub children = %+v (status %d) — the suite-missing result nests directly under its parentSuite+subSuite", subNode.Children, status)
	}
	_ = fmt.Sprint(subNode.Children[0].Result.ID)
	// the control keeps its full chain: P → S → Sub (the S group under P)
	sNode2 := findNode(pNode.Children, "S")
	if sNode2 == nil {
		t.Fatalf("P children lack S (the control's suite): %+v", pNode.Children)
	}
	status, ps := getTree(t, e, base+"?group_by=suite&node="+url.QueryEscape(sNode2.Path))
	if status != 200 || len(ps.Children) != 1 || ps.Children[0].Name != "Sub" {
		t.Errorf("P/S children = %+v (status %d), want the control's Sub group", ps.Children, status)
	}

	// MIXED SAME-LEVEL TREES (add-report-refinements item 5, extending
	// this fixture): some tests carry suites, others carry none — the
	// suite FOLDER and the BARE tests render at the SAME root level
	// (upstream createTree: a leaf-less chain ends at parentGroups, and
	// parentGroups for a bare result is [root] — groups and leaves are
	// siblings under root, exactly this shape).
	status, suiteRoot2 := getTree(t, e, base+"?group_by=suite")
	if status != 200 {
		t.Fatalf("suite root (mixed): %d", status)
	}
	var rootGroups int
	rootLeafNames := map[string]bool{}
	for _, c := range suiteRoot2.Children {
		if c.Type == "group" {
			rootGroups++
		} else if c.Type == "result" {
			rootLeafNames[c.Result.Name] = true
		}
	}
	// the results with NO suite-composite labels sit at the root: the
	// bare one plus the three behaviors-only ones (their epic/feature/
	// story labels are not suite levels — under suites they are bare)
	wantLeaves := map[string]bool{"bare": true, "story only": true, "feature only": true, "epic story": true}
	if rootGroups < 1 || len(rootLeafNames) != len(wantLeaves) {
		t.Errorf("mixed root = %d groups + %d leaves (%v), want ≥1 suite folder AND the suite-less tests AT THE SAME LEVEL", rootGroups, len(rootLeafNames), rootLeafNames)
	}
	for name := range rootLeafNames {
		if !wantLeaves[name] {
			t.Errorf("unexpected root leaf %q — only suite-less results may sit at the root", name)
		}
	}
	// suite-only and subSuite-only results (no parentSuite) sit at the
	// root next to P — same depth, no wrapper: S (f), Sub (e), P (a/g).
	for _, want := range []string{"P", "S", "Sub"} {
		if findNode(suiteRoot2.Children, want) == nil {
			t.Errorf("mixed root lacks the %q group (same-level law): %+v", want, suiteRoot2.Children)
		}
	}
}

// treeResultJSON is the fixture builder shared by the tree fixtures: an
// allure2 result object with labels only.
func treeResultJSON(t *testing.T) func(uuid, name, status string, labels [][2]string) string {
	t.Helper()
	return func(uuid, name, status string, labels [][2]string) string {
		var b []byte
		b = append(b, `{"uuid":"`+uuid+`","historyId":"hist-`+uuid+`","name":"`+name+
			`","fullName":"`+name+`","status":"`+status+`","stage":"finished","start":1000,"stop":2000,"labels":[`...)
		for i, l := range labels {
			if i > 0 {
				b = append(b, ',')
			}
			b = append(b, `{"name":"`+l[0]+`","value":"`+l[1]+`"}`...)
		}
		b = append(b, `]}`...)
		return string(b)
	}
}

// TestResultsGroupingsEndpoint pins the settings-derived grouped-by list
// (add-grouping-settings task 1.2/1.3): default Suites only, the
// setting's order verbatim, the honest 400 naming the accepted tabs,
// unknown project 404s.
func TestResultsGroupingsEndpoint(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	reqUpload(t, e, "grp", "ci#0", "warm", "case-warm", "passed", nil, nil) // project row

	// default: exactly one tab, Suites (the user's law)
	st, body := reqGet(t, e, "/api/v1/projects/grp/results/groupings")
	if st != 200 {
		t.Fatalf("groupings: %d %v", st, body)
	}
	data, _ := body["data"].([]any)
	if len(data) != 1 {
		t.Fatalf("default groupings = %v, want one tab", data)
	}
	tab, _ := data[0].(map[string]any)
	if tab["key"] != "suite" || tab["label"] != "Suites" {
		t.Fatalf("default tab = %v, want suite/Suites", tab)
	}

	// the setting drives the list, order verbatim
	if st, body := reqDo(e, http.MethodPut, "/api/v1/projects/grp/settings", map[string]any{
		"values": map[string]any{"grouping_options": []string{"behaviors", "suites"}}}); st != 200 {
		t.Fatalf("settings put: %d %v", st, body)
	}
	st, body = reqGet(t, e, "/api/v1/projects/grp/results/groupings")
	data, _ = body["data"].([]any)
	if st != 200 || len(data) != 2 {
		t.Fatalf("groupings after setting: %d %v", st, data)
	}
	if t0, _ := data[0].(map[string]any); t0["key"] != "behaviors" {
		t.Fatalf("tab[0] = %v, want behaviors (order verbatim)", data[0])
	}
	if t1, _ := data[1].(map[string]any); t1["key"] != "suite" {
		t.Fatalf("tab[1] = %v, want suite", data[1])
	}

	// invalid values refuse at the settings write, naming the accepted tabs
	// (files was dropped from the vocabulary — add-report-refinements item 9)
	st, body = reqDo(e, http.MethodPut, "/api/v1/projects/grp/settings", map[string]any{
		"values": map[string]any{"grouping_options": []string{"suites", "nope"}}})
	if st != 400 {
		t.Fatalf("unknown tab accepted: %d %v", st, body)
	}
	if msg, _ := body["message"].(string); !strings.Contains(msg, "suites | behaviors | packages") {
		t.Fatalf("refusal %q must name the accepted list", msg)
	}
	st, body = reqDo(e, http.MethodPut, "/api/v1/projects/grp/settings", map[string]any{
		"values": map[string]any{"grouping_options": []string{"files"}}})
	if st != 400 {
		t.Fatalf("dropped tab (files) accepted: %d %v", st, body)
	}
	st, body = reqDo(e, http.MethodPut, "/api/v1/projects/grp/settings", map[string]any{
		"values": map[string]any{"grouping_options": []string{"suites", "suites"}}})
	if st != 400 {
		t.Fatalf("duplicate tab accepted: %d %v", st, body)
	}
	// the rejected writes never landed — order from the good write stands
	st, body = reqGet(t, e, "/api/v1/projects/grp/results/groupings")
	if data, _ = body["data"].([]any); st != 200 || len(data) != 2 {
		t.Fatalf("rejected write leaked: %d %v", st, data)
	}

	// EMPTY array = the stored hide-all (item 9: "and hide-all") — no
	// grouping tabs; the web offers only its always-on Flat list
	if st, _ := reqDo(e, http.MethodPut, "/api/v1/projects/grp/settings", map[string]any{
		"values": map[string]any{"grouping_options": []string{}}}); st != 200 {
		t.Fatal("empty array must be storable (the hide-all)")
	}
	st, body = reqGet(t, e, "/api/v1/projects/grp/results/groupings")
	if data, _ := body["data"].([]any); st != 200 || len(data) != 0 {
		t.Fatalf("hide-all groupings = %d %v, want an empty list", st, data)
	}

	// unknown project: 404 (settings-plane posture)
	if st, _ := reqGet(t, e, "/api/v1/projects/nope/results/groupings"); st != 404 {
		t.Fatalf("unknown project groupings: %d", st)
	}
}
