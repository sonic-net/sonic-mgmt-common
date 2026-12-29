package cvl

import (
	"fmt"
	"strings"
	"testing"

	"github.com/antchfx/xmlquery"
	"github.com/antchfx/xpath"
)

func TestJoinPredicates(t *testing.T) {
	tests := []struct{ in, want string }{
		{`../A_LIST[x=current()][y='1']/z`, `../A_LIST[x=current() and y='1']/z`},
		{`../A_LIST[x=current()]  [y='1']`, `../A_LIST[x=current() and y='1']`},
		{`../A_LIST[x='a][b'][y="c]["]`, `../A_LIST[x='a][b' and y="c]["]`},
		{`re-match(., '[A-Z][0-9]')`, `re-match(., '[A-Z][0-9]')`},
		{`re-match(., "[a] [b]") and ../A_LIST[x][y]`, `re-match(., "[a] [b]") and ../A_LIST[x and y]`},
		{`x] [`, `x and `},
		{`x]`, `x]`},
		{`x = 'unterminated][`, `x = 'unterminated][`},
	}
	for _, tc := range tests {
		if got := joinPredicates(tc.in); got != tc.want {
			t.Errorf("joinPredicates(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// An expression that does not compile falls back to one that always fails.
func TestCompileXpath(t *testing.T) {
	doc := &xmlquery.Node{Type: xmlquery.DocumentNode}
	if exp := compileXpath("must", "T_LIST", "true()"); !xmlquery.Eval(doc, doc, exp) {
		t.Errorf("true() evaluated to false")
	}
	exp := compileXpath("must", "T_LIST", "re-match('a', '(')")
	if exp == nil {
		t.Fatalf("compileXpath returned nil")
	}
	if xmlquery.Eval(doc, doc, exp) {
		t.Errorf("invalid expression evaluated to true")
	}
}

// Requires the vendored xpath patch that implements re-match().
func TestXPathReMatch(t *testing.T) {
	doc := &xmlquery.Node{Type: xmlquery.DocumentNode}
	top := &xmlquery.Node{Type: xmlquery.ElementNode, Data: "c"}
	xmlquery.AddChild(doc, top)
	for _, kv := range [][2]string{
		{"val", "P1D"}, {"pat", ".*[DHM].*"}, {"badpat", "("}, {"cr", "a\rb"},
	} {
		n := &xmlquery.Node{Type: xmlquery.ElementNode, Data: kv[0]}
		xmlquery.AddChild(top, n)
		xmlquery.AddChild(n, &xmlquery.Node{Type: xmlquery.TextNode, Data: kv[1]})
	}

	tests := []struct {
		expr string
		want bool
	}{
		{`re-match('P1D', '.*[DHM].*')`, true},
		{`re-match('PT', '.*[DHM].*')`, false},
		{`re-match('1.22.333', '\d{1,3}\.\d{1,3}\.\d{1,3}')`, true},
		{`re-match('1.22.333', '\d{1,3}')`, false},
		{`re-match('ab', 'a|b')`, false},
		{`re-match('', '')`, true},
		{`re-match('', 'a|')`, true},
		{`re-match('a', '^a')`, false},
		{`re-match('^a$', '^a$')`, true},
		{`re-match('$', '[$^]')`, true},
		{`re-match(c/cr, 'a.b')`, false},
		{`re-match(c/cr, 'a\rb')`, true},
		{`re-match('١٢', '\d+')`, true},
		{`re-match(' ', '\s')`, false},
		{`re-match('_', '\w')`, false},
		{`re-match('$', '\w')`, true},
		{`re-match('éЖ', '\p{L}+')`, true},
		{`re-match('é', '\p{IsBasicLatin}')`, false},
		{`re-match('α', '\p{IsGreek}')`, true},
		{`re-match('a:b', '\i\c*')`, true},
		{`re-match('bcd', '[a-z-[aeiou]]+')`, true},
		{`re-match('bad', '[a-z-[aeiou]]+')`, false},
		{`re-match('-', '[a-]')`, true},
		{`re-match(c/val, c/pat)`, true},
		{`re-match(c/missing, '')`, true},
		{`re-match(c/missing, 'a')`, false},
		{`re-match(12, '\d+')`, true},
		{`re-match(1 = 1, 'true')`, true},
		{`not(re-match('PT', '.*[DHM].*'))`, true},
		{`re-match('(', c/badpat)`, false},
		{`re-match('a', 'a{01}')`, true},
		{`re-match('aa', 'a{01,02}')`, true},
		{`re-match('aaa', 'a{01,02}')`, false},
		{`re-match('aa', 'a{002,}')`, true},
		{`re-match('', 'a{0}')`, true},
	}
	as := func(n int) string { return strings.Repeat("a", n) }
	for _, tc := range []struct {
		pat  string
		n    int
		want bool
	}{
		{"a{1001}", 1001, true}, {"a{1001}", 1000, false}, {"a{1001}", 1002, false},
		{"a{1001,}", 1000, false}, {"a{1001,}", 1001, true}, {"a{1001,}", 3000, true},
		{"a{0,1500}", 0, true}, {"a{0,1500}", 1500, true}, {"a{0,1500}", 1501, false},
		{"a{999,1002}", 998, false}, {"a{999,1002}", 999, true},
		{"a{999,1002}", 1002, true}, {"a{999,1002}", 1003, false},
		{"(a{2}){600}", 1200, true}, {"(a{2}){600}", 1198, false}, {"(a{2}){600}", 1201, false},
		{"((a{2}){30}){40}", 2400, true}, {"((a{2}){30}){40}", 2402, false},
	} {
		expr := "re-match('" + as(tc.n) + "', '" + tc.pat + "')"
		tests = append(tests, struct {
			expr string
			want bool
		}{expr, tc.want})
	}
	for _, tc := range tests {
		exp, err := xpath.Compile(tc.expr)
		if err != nil {
			t.Errorf("Compile(%q): %v", tc.expr, err)
			continue
		}
		if got := xmlquery.Eval(doc, doc, exp); got != tc.want {
			expr := tc.expr
			if len(expr) > 120 {
				expr = expr[:60] + "..." + expr[len(expr)-60:]
			}
			t.Errorf("%s = %v, want %v", expr, got, tc.want)
		}
	}

	for _, pat := range []string{
		`(`, `)`, `]`, `{`, `a**`, `a*?`, `(?:a)`, `\b`, `\$`, `[a-c-e]`, `[]`,
		`a{3,2}`, `a{x}`, `\p{IsFoo}`, `\p{Xx}`, `[z-a]`,
		`a{2000000000}`, `a{0,2000000000}`, `a{99999999999999999999}`, `a{1,99999999999999999999}`,
		`a{9223372036854775807}`, `(a{1000}){9223372036854775807}`,
		`(a{1000}){0,9223372036854775807}`, `(a{1000}){9223372036854775806,9223372036854775807}`,
	} {
		expr := "re-match('a', '" + pat + "')"
		if _, err := xpath.Compile(expr); err == nil {
			t.Errorf("Compile(%q) accepted an invalid pattern", expr)
		}
	}
	if _, err := xpath.Compile("re-match('a', 'a{1000000}')"); err != nil {
		t.Errorf("Compile single large repeat: %v", err)
	}
	many := strings.Repeat("a{1000000}", 400)
	if _, err := xpath.Compile("re-match('a', '" + many + "')"); err == nil {
		t.Errorf("Compile(%d large repeats) accepted an oversized pattern", 400)
	}
	for _, expr := range []string{`re-match('a')`, `re-match('a', 'a', 'a')`} {
		if _, err := xpath.Compile(expr); err == nil {
			t.Errorf("Compile(%q) accepted the wrong number of arguments", expr)
		}
	}

	doc2 := &xmlquery.Node{Type: xmlquery.DocumentNode}
	for i := 0; i < 1100; i++ {
		pat := fmt.Sprintf("x%d", i)
		exp, err := xpath.Compile(fmt.Sprintf("re-match('%s', '%s')", pat, pat))
		if err != nil {
			t.Fatalf("Compile unique pattern %d: %v", i, err)
		}
		if !xmlquery.Eval(doc2, doc2, exp) {
			t.Fatalf("re-match of unique pattern %d was false", i)
		}
	}
}
