// Integration tests for the grouped results tree API (add-ui-refactor
// D5/D7): suite/behaviors/package/file/label groupings, lazy one-level
// expansion, per-node counts + verdict mix, RSQL filter interplay, and the
// children cap with the truncated flag — against a seeded multi-suite
// fixture through the real ingest lane.
package server_test

import (
	"encoding/json"
	"fmt"
	"net/url"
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
	e := newEnv(t, nil)
	id := seedTree(t, e, "tree", "run-1")
	base := "/api/v1/projects/tree/testruns/" + id + "/results/tree"

	// Root: parentSuite-level summaries ONLY (lazy) — no result leaves.
	status, root := getTree(t, e, base+"?group_by=suite")
	if status != 200 {
		t.Fatalf("tree status = %d", status)
	}
	if len(root.Levels) != 3 || root.Levels[0] != "parentSuite" {
		t.Errorf("levels = %v", root.Levels)
	}
	if len(root.Children) != 3 {
		t.Fatalf("root children = %d (%+v), want API, Web, Unknown suite", len(root.Children), root.Children)
	}
	if root.Children[0].Name != "API" || root.Children[1].Name != "Web" || root.Children[2].Name != "Unknown suite" {
		t.Errorf("root order = %s, %s, %s; want API, Web, Unknown suite (key asc, Unknown last)",
			root.Children[0].Name, root.Children[1].Name, root.Children[2].Name)
	}
	for _, c := range root.Children {
		if c.Type != "group" || !c.Expandable || c.Result != nil {
			t.Errorf("root child %s: type=%s expandable=%v result=%v — must be a lazy group", c.Name, c.Type, c.Expandable, c.Result)
		}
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
	// Expand Web/Shop → one Unknown story group (subSuite absent).
	status, shopNode := getTree(t, e, base+"?group_by=suite&node="+url.QueryEscape(shop.Path))
	if status != 200 {
		t.Fatalf("expand Shop: status=%d", status)
	}
	if len(shopNode.Children) != 1 || shopNode.Children[0].Name != "Unknown story" {
		t.Errorf("Shop subSuites = %+v, want one Unknown story", shopNode.Children)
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
	e := newEnv(t, nil)
	id := seedTree(t, e, "tree", "run-2")
	base := "/api/v1/projects/tree/testruns/" + id + "/results/tree"

	// behaviors: epic → feature → story.
	status, beh := getTree(t, e, base+"?group_by=behaviors")
	if status != 200 || len(beh.Levels) != 3 || beh.Levels[0] != "epic" {
		t.Fatalf("behaviors root: status=%d levels=%v", status, beh.Levels)
	}
	// epics: api, auth, payments, Unknown epic.
	if len(beh.Children) != 4 {
		t.Fatalf("epics = %+v", beh.Children)
	}
	if beh.Children[3].Name != "Unknown epic" {
		t.Errorf("Unknown epic must sort last, got order %+v", beh.Children)
	}
	status, authEpic := getTree(t, e, base+"?group_by=behaviors&node="+url.QueryEscape(findNode(beh.Children, "auth").Path))
	if status != 200 || len(authEpic.Children) != 1 || authEpic.Children[0].Name != "signin" {
		t.Fatalf("auth features = %+v", authEpic.Children)
	}

	// package: every result lacks the label → one Unknown package.
	status, pkg := getTree(t, e, base+"?group_by=package")
	if status != 200 || len(pkg.Children) != 1 || pkg.Children[0].Name != "Unknown package" || pkg.Children[0].Counters.Total != 6 {
		t.Fatalf("package root = %+v", pkg.Children)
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
	// blocker(1), critical(3), minor(1), Unknown(1) — critical counts z,b,e.
	if len(sev.Children) != 4 {
		t.Fatalf("severity groups = %+v", sev.Children)
	}
	if n := findNode(sev.Children, "critical"); n == nil || n.Counters.Total != 3 || n.Counters.Failed != 1 || n.Counters.Passed != 2 {
		t.Errorf("critical = %+v, want total=3 failed=1 passed=2", n)
	}
	if findNode(sev.Children, "Unknown severity") == nil {
		t.Errorf("unknown severity missing: %+v", sev.Children)
	}

	// owner: alice(2), bob(2), carol(1), Unknown(1).
	status, own := getTree(t, e, base+"?group_by=owner")
	if status != 200 || len(own.Children) != 4 {
		t.Fatalf("owner groups = %+v", own.Children)
	}
	if n := findNode(own.Children, "alice"); n == nil || n.Counters.Total != 2 {
		t.Errorf("alice = %+v", n)
	}
}

func TestResultsTreeFilterInterplay(t *testing.T) {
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

// TestResultsTreeNodePathEscaping pins the empty-segment escape: a suite
// chain ending in an absent subSuite encodes distinctly from the parent
// chain (Unknown groups expand correctly through ?node=).
func TestResultsTreeNodePathEscaping(t *testing.T) {
	e := newEnv(t, nil)
	id := seedTree(t, e, "tree", "run-5")
	base := "/api/v1/projects/tree/testruns/" + id + "/results/tree"

	status, root := getTree(t, e, base+"?group_by=suite")
	if status != 200 {
		t.Fatalf("root = %d", status)
	}
	unknown := findNode(root.Children, "Unknown suite")
	if unknown == nil {
		t.Fatal("no Unknown suite group")
	}
	if unknown.Path == "" {
		t.Fatal("Unknown suite path must not collapse onto the root path")
	}
	status, unk := getTree(t, e, base+"?group_by=suite&node="+url.QueryEscape(unknown.Path))
	if status != 200 {
		t.Fatalf("expand Unknown suite: status=%d", status)
	}
	if unk.NodeName != "" || unk.Results != 1 || unk.Children[0].Counters.Broken != 1 {
		t.Errorf("Unknown suite node = name:%q results:%d children:%+v", unk.NodeName, unk.Results, unk.Children)
	}
	// And down to its leaf: suite level → Unknown story → the CLI result.
	suitePath := unk.Children[0].Path
	status, story := getTree(t, e, base+"?group_by=suite&node="+url.QueryEscape(suitePath))
	if status != 200 || len(story.Children) != 1 || story.Children[0].Name != "Unknown story" {
		t.Fatalf("Unknown suite sublevels = status:%d %+v", status, story.Children)
	}
	status, leaf := getTree(t, e, base+"?group_by=suite&node="+url.QueryEscape(story.Children[0].Path))
	if status != 200 || len(leaf.Children) != 1 || leaf.Children[0].Result == nil {
		t.Fatalf("Unknown suite leaves = status:%d %+v", status, leaf.Children)
	}
	_ = fmt.Sprint(leaf.Children[0].Result.ID) // id present
}
