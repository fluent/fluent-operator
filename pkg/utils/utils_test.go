package utils

import (
	"strings"
	"testing"
	"time"
)

// md5 of "team-a"
const teamA = "9320270de4ff6824ae7a21f729fb7d44"

func TestGenerateNamespacedMatchRegExpr(t *testing.T) {
	const (
		p       = `^` + teamA + `\.`
		guard   = `^(?=` + teamA + `)(?:`
		nothing = p + `(?!)`
	)
	tests := []struct{ name, in, want string }{
		// Without alternation the output is the prefix plus the expression.
		{"plain", `kube\..*`, p + `kube\..*`},
		{"anchored", `^kube\..*`, p + `kube\..*`},
		{"class", `[)]`, p + `[)]`},
		{"escaped paren", `\)`, p + `\)`},
		{"lookahead", `(?=k)kube.*`, p + `(?=k)kube.*`},
		{"unbalanced", `foo)`, p + `foo)`},
		{"trailing space", `foo `, p + `foo `},
		{"extended comment", `(?x)foo #c`, p + `(?x)foo #c`},
		{"already prefixed", `^^` + teamA + `\.x`, p + `x`},
		{"single anchor and hash", `^` + teamA + `\.x`, p + teamA + `\.x`},

		{"alternation", `x|.*`, guard + p + `x|.*)`},
		{"two expressions", `kube.*app-a|kube.*app-b`, guard + p + `kube.*app-a|kube.*app-b)`},
		{"branch covering the prefix", `x|.*\.kube\..*`, guard + p + `x|.*\.kube\..*)`},
		{
			"branches with the hash", p + `kube.*app-a|` + p + `kube.*app-b`,
			guard + p + teamA + `\.kube.*app-a|` + p + `kube.*app-b)`,
		},
		{"leading quantifier", `*foo|.*app-b`, guard + p + `*foo|.*app-b)`},
		{"already prefixed alternation", `^^` + teamA + `\.x|.*`, guard + p + `x|.*)`},
		{"grouped alternation", `(a|b)\.log`, guard + p + `(a|b)\.log)`},
		{"trailing space alternation", "x|y \t", guard + p + `x|y)`},

		{"parens in class", `x|[)(]`, guard + p + `x|[)(])`},
		{"nested class", `x|[a[)]]`, guard + p + `x|[a[)]])`},
		{"leading bracket in class", `x|[])]`, guard + p + `x|[])])`},
		{"posix class", `x|[[:alpha:])]`, guard + p + `x|[[:alpha:])])`},
		{"negated posix class", `x|[[:^alpha:])]`, guard + p + `x|[[:^alpha:])])`},
		{"unclosed posix class", `x|[[:a]b)]`, guard + p + `x|[[:a]b)])`},
		{"malformed posix class", `x|[[:a:b:](y)`, guard + p + `x|[[:a:b:](y))`},
		{"negated class", `x|[^])]`, guard + p + `x|[^])])`},
		{"escapes", `x|\)\(\\`, guard + p + `x|\)\(\\)`},
		{"control escapes", `x|\c)\C-(\M-)\M-\C-(`, guard + p + `x|\c)\C-(\M-)\M-\C-()`},
		{"comment group", `x|(?#(\))y`, guard + p + `x|(?#(\))y)`},
		{"lookahead alternation", `x|(?=k)kube.*`, guard + p + `x|(?=k)kube.*)`},

		{"extended comment is dropped", `(?x)x|.* #c)(`, guard + p + `(?x)x|.* )`},
		{"extended comment ends at newline", "(?x)x| #)\n.*", guard + p + "(?x)x| #)\n.*)"},
		{"extended in a closed group", `(?x:a|b)#c`, guard + p + `(?x:a|b)#c)`},
		{"extended switched off", `(?x)a(?-x)|b#c`, guard + p + `(?x)a(?-x)|b#c)`},
		{"extended hash in class", `(?x)a|[#]`, guard + p + `(?x)a|[#])`},

		{"closes early", `x)|(.*`, nothing},
		{"closes early after malformed posix class", `x[[:a:b:])|.*|(]`, nothing},
		{"malformed posix class with variable", `x[[:a:${A}b:])|.*|(]`, nothing},
		{"unopened", `x|y)`, nothing},
		{"unclosed", `x|(y`, nothing},
		{"unclosed class", `x|[a[)]`, nothing},
		{"unclosed comment group", `x|(?#y`, nothing},
		{"trailing backslash", `x|y\ `, nothing},
		{"closes early after control escape", `x\c()|(.*`, nothing},

		// Fluent Bit expands variables after the config is rendered.
		{"variable", `kube\.${NS}\..*|x`, guard + p + `kube\.${NS}\..*|x)`},
		{"variable with default", `${A:-kube}.*|x`, guard + p + `${A:-kube}.*|x)`},
		{"variable with grouped default", `${A:-(a|b)}\.log|x`, guard + p + `${A:-(a|b)}\.log|x)`},
		{"nested variables", `${A:-${B:-(c)}}|x`, guard + p + `${A:-${B:-(c)}}|x)`},
		{"variable in group and class", `(${A}|[a${B}])x`, guard + p + `(${A}|[a${B}])x)`},
		{"variable after backslash", `x|\${A}y`, guard + p + `x|\${A}y)`},
		{"variable without alternation", `x${(})y`, p + `x${(})y`},
		{"same variable in two groups", `(${A})(${A})|x`, guard + p + `(${A})(${A})|x)`},
		{"not a default", `${A:x(}|y`, guard + p + `${A:x(}|y)`},
		{"variable in extended comment", `(?x)x|y #${A})`, guard + p + `(?x)x|y )`},
		{"unterminated variable", `x|${A()`, guard + p + `x|${A())`},
		{"unterminated only", `x|(${A`, nothing},
		{"text dropped by Fluent Bit", `x|${A}(y${B`, guard + p + `x|${A})`},
		{"text dropped before empty variable", `x|${A}(y${}z`, guard + p + `x|${A}(y${}z)`},
		{"empty variable stops expansion", `x|${}${(}`, nothing},

		{"parens in names", `x${(})|(${)}.*`, nothing},
		{"paren in default", `x${A:-)}|(.*`, nothing},
		{"parens in defaults", `x${A:-)|(}.*`, nothing},
		{"paren in nested default", `x${A:-${B:-)|(}}.*`, nothing},
		{"escaped by backslash if unset", `x|\${A}(y)`, nothing},
		{"group type changed", `x|(?${A:-#}()y)`, nothing},
		{"class empty if unset", `x|[${A}]`, nothing},
		{"class opened in default", `x|${A:-[}(]`, nothing},
		{"comment start depends on variable", `(?x)x|${A:-#}y`, nothing},
		{"extended mode depends on variable", `${A:-(?x)}x|y#)`, nothing},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GenerateNamespacedMatchRegExpr("team-a", tt.in); got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestGenerateNamespacedMatchRegExprManyVariables(t *testing.T) {
	const n = 20000
	guard := `^(?=` + teamA + `)(?:^` + teamA + `\.`
	tests := []struct {
		name, in string
		refused  bool
	}{
		{"plain", `x|` + strings.Repeat(`${A}`, n), false},
		{"balanced defaults", `x|` + strings.Repeat(`${A:-(a|b)}`, n), false},
		{"after backslash", `x|` + strings.Repeat(`\${A}y`, n), false},
		{"last one unbalanced", `x|` + strings.Repeat(`${A}`, n) + `${B:-)}`, true},
		{"unbalanced", `x|` + strings.Repeat(`${A:-(}`, n), true},
		{"unbalanced classes", `x|` + strings.Repeat(`${A:-[}`, n), true},
		{"extended modes", `x|` + strings.Repeat(`(${A:-(?x)}`, n), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := guard + tt.in + `)`
			if tt.refused {
				want = `^` + teamA + `\.(?!)`
			}
			start := time.Now()
			if got := GenerateNamespacedMatchRegExpr("team-a", tt.in); got != want {
				t.Errorf("unexpected result of length %d, want length %d", len(got), len(want))
			}
			t.Log(time.Since(start))
		})
	}
}
