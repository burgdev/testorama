package main

// mdtext_test.go — mdText's law, pinned on the function itself: outside
// code spans and HTML comments it escapes what MDX would read as a JSX tag
// or a JavaScript expression (P-11's angle brackets, P-14's braces); inside
// them nothing is touched, so a regex written as inline code in the source
// stays a regex on the page.

import "testing"

func TestMdTextEscapesMDXMarkersOutsideCode(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"a {1,32} b", "a &#123;1,32&#125; b"},
		{"x <slug> y >=1 <2", "x &lt;slug&gt; y &gt;=1 &lt;2"},
		{"`[A-Za-z0-9._-]{1,32}` stays", "`[A-Za-z0-9._-]{1,32}` stays"},
		{"`plugin:<slug>` in code", "`plugin:<slug>` in code"},
		{"<!-- a {comment} with <tags> --> after", "<!-- a {comment} with <tags> --> after"},
		{"<!-- unterminated {comment}", "<!-- unterminated {comment}"},
		{"toggle `a` {b} `c` {d}", "toggle `a` &#123;b&#125; `c` &#123;d&#125;"},
		{"no markers at all", "no markers at all"},
	} {
		if got := mdText(c.in); got != c.want {
			t.Fatalf("mdText(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
