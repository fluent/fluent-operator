package utils

import (
	"crypto/md5"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// yamlComment matches the start of a comment after an unquoted YAML value.
var yamlComment = regexp.MustCompile(`[ \t]+#`)

// GenerateNamespacedMatchRegExprForYaml is GenerateNamespacedMatchRegExpr for a value that is written to YAML
// without quotes, where a blank followed by '#' starts a comment.
func GenerateNamespacedMatchRegExprForYaml(namespace string, matchRegex string) string {
	rendered := prefixMatchRegex(namespace, matchRegex)
	if loc := yamlComment.FindStringIndex(rendered); loc != nil {
		if value := rendered[:loc[0]]; strings.Contains(value, "|") {
			return ScopeMatchRegex(namespace, value)
		}
		return rendered
	}
	return ScopeMatchRegex(namespace, rendered)
}

// ScopeMatchRegex makes every branch of an already prefixed match_regex apply to tags of the namespace only.
// Expressions without alternation are returned unchanged. An expression whose groups are not balanced, or may
// not be once Fluent Bit has expanded its variables, is replaced by one that matches nothing.
func ScopeMatchRegex(namespace string, matchRegex string) string {
	if !strings.Contains(matchRegex, "|") {
		return matchRegex
	}
	hash := fmt.Sprintf("%x", md5.Sum([]byte(namespace)))
	// Fluent Bit trims trailing blanks, which the added parenthesis would otherwise follow.
	matchRegex = strings.TrimRight(matchRegex, " \t\r\n\v\f")
	end, ok := matchRegexEnd(matchRegex)
	if !ok {
		return fmt.Sprintf(`^%s\.(?!)`, hash)
	}
	return fmt.Sprintf("^(?=%s)(?:%s)", hash, matchRegex[:end])
}

// matchRegexEnd returns where expr can be closed with a parenthesis: its end, or the start of a trailing
// extended mode (?x) comment. It returns false if there is no such place for every way to expand its variables.
func matchRegexEnd(expr string) (int, bool) {
	parts, end := splitVariables(expr, 0)
	s := regexScanner{states: []regexState{{group: &regexGroup{}, comment: -1}}, maxSteps: 256 + 16*len(expr)}
	s.scanParts(parts, true)
	if s.failed {
		return 0, false
	}
	comment := s.states[0].comment
	for _, st := range s.states {
		balanced := st.group.parent == nil && st.class == 0 && (st.mode == inText || st.mode == inLineComment)
		if !balanced || st.comment != comment {
			return 0, false
		}
	}
	switch {
	case comment == inVariable:
		return 0, false
	case comment >= 0:
		return comment, true
	}
	return end, true
}

// maxVariableDepth is how deep Fluent Bit expands variables in default values.
const maxVariableDepth = 16

// variablePart is literal text, or a variable with its default value.
type variablePart struct {
	text     string
	pos      int // position of text, or inVariable
	variable bool
	fallback []variablePart
	invalid  bool // the default value cannot be expanded
}

// splitVariables splits s like env_var_translate in Fluent Bit. It also returns the end of the text in use, as
// text after the last variable is dropped if another reference is not closed.
func splitVariables(s string, depth int) ([]variablePart, int) {
	var parts []variablePart
	pos := func(i int) int {
		if depth > 0 {
			return inVariable
		}
		return i
	}
	i := 0
	for {
		start := strings.Index(s[i:], "${")
		if start < 0 {
			break
		}
		start += i
		n := variableLen(s[start:])
		if n < 0 {
			if len(parts) > 0 {
				return parts, i
			}
			break
		}
		if n == len("${}") || n-len("${}") >= 4096 { // not expanded, and nothing after it is
			if len(parts) > 0 {
				i = start + n
			}
			break
		}
		if start > i {
			parts = append(parts, variablePart{text: s[i:start], pos: pos(i)})
		}
		part := variablePart{variable: true}
		_, value, found := strings.Cut(s[start+2:start+n-1], ":")
		if value, isDefault := strings.CutPrefix(value, "-"); found && isDefault {
			if !strings.Contains(value, "${") {
				part.fallback = []variablePart{{text: value, pos: inVariable}}
			} else if depth == maxVariableDepth {
				part.invalid = true
			} else {
				part.fallback, _ = splitVariables(value, depth+1)
			}
		}
		parts = append(parts, part)
		i = start + n
	}
	return append(parts, variablePart{text: s[i:], pos: pos(i)}), len(s)
}

// variableLen returns the length of the ${VAR} reference s starts with, or -1 if it is not closed.
func variableLen(s string) int {
	depth := 0
	for i := 0; i < len(s); i++ {
		if strings.HasPrefix(s[i:], "${") {
			depth++
			i++
		} else if s[i] == '}' {
			if depth--; depth == 0 {
				return i + 1
			}
		}
	}
	return -1
}

type regexMode uint8

const (
	inText         regexMode = iota
	inEscape                 // after '\'
	inControl                // after \c, \C- or \M-, which also consume the next character
	inControlDash            // after \C or \M
	inGroupStart             // after '('
	inGroupType              // after '(?'
	inGroupOptions           // after '(?' and an option such as x
	inCommentGroup           // after '(?#'
	inCommentGroupEscape
	inLineComment // after '#' in extended mode
	inClassStart  // after '['
	inNegatedClassStart
)

// inVariable is the position of text that comes from the default value of a variable.
const inVariable = -2

// regexGroup is an open group. The outermost one has no parent.
type regexGroup struct {
	parent   *regexGroup
	depth    int
	extended bool
}

type regexState struct {
	mode     regexMode
	class    int // depth of nested character classes
	group    *regexGroup
	extended bool // in inGroupOptions, whether x is set
	negated  bool // in inGroupOptions, whether '-' was seen
	comment  int  // where the current extended mode comment starts, or -1
}

// regexScanner finds groups in an expression using the Ruby syntax of Onigmo, the regex engine of Fluent Bit.
// It follows all states the variables can lead to at once, so the work does not grow with their combinations.
type regexScanner struct {
	states []regexState
	steps  int
	// maxSteps leaves a few steps per character, plus room for variables that keep the states apart.
	maxSteps int
	failed   bool
}

// scanParts scans parts. final is set if the expression ends with them.
func (s *regexScanner) scanParts(parts []variablePart, final bool) {
	for i, p := range parts {
		if s.failed {
			return
		}
		if !p.variable {
			s.scanText(p.text, p.pos, final && i == len(parts)-1)
			continue
		}
		// The value is not known, so assume ordinary text.
		before := slices.Clone(s.states)
		s.scanText("v", inVariable, false)
		if p.invalid || s.failed {
			continue
		}
		set := s.states
		s.states = before
		s.scanParts(p.fallback, false)
		s.states = append(s.states, set...)
		s.mergeStates()
	}
}

func (s *regexScanner) scanText(text string, pos int, final bool) {
	for i := 0; i < len(text) && !s.failed; i++ {
		at := pos
		if pos != inVariable {
			at += i
		}
		s.steps += len(s.states)
		if s.steps > s.maxSteps {
			s.failed = true
			return
		}
		literal, known := false, true
		if text[i] == '[' && slices.ContainsFunc(s.states, regexState.startsNestedClass) {
			var n int
			literal, known, n = literalBracket(text[i+1:], final)
			s.steps += n
		}
		for j := range s.states {
			if (literal || !known) && s.states[j].startsNestedClass() {
				skipped := s.states[j]
				skipped.mode = inText
				if literal {
					s.states[j] = skipped
					continue
				}
				s.states = append(s.states, skipped)
			}
			if !s.states[j].next(text[i], at) {
				s.failed = true
				return
			}
		}
		s.mergeStates()
	}
}

func (s *regexScanner) mergeStates() {
	if len(s.states) < 2 {
		return
	}
	seen := make(map[regexState]struct{}, len(s.states))
	textDepth := -1
	s.states = slices.DeleteFunc(s.states, func(st regexState) bool {
		// The same text cannot close a different number of groups, so one of the states ends up unbalanced.
		if st.mode == inText && st.class == 0 {
			if textDepth >= 0 && textDepth != st.group.depth {
				s.failed = true
			}
			textDepth = st.group.depth
		}
		_, dup := seen[st]
		seen[st] = struct{}{}
		return dup
	})
}

// posixClass matches the start of a [:name:] class after the first colon.
var posixClass = regexp.MustCompile(
	`^\^?(?:alnum|alpha|blank|cntrl|digit|graph|lower|print|punct|space|upper|xdigit|ascii|word)`)

// literalBracket reports whether a '[' inside a class is an ordinary character. This is the case if it starts
// something like [:a:b:] that is not a POSIX class. rest is the text after it, and known is false if that is
// not enough to decide. It also returns the length of the text it looked at.
func literalBracket(rest string, final bool) (literal, known bool, n int) {
	if rest == "" {
		return false, final, 0
	}
	if rest[0] != ':' {
		return false, true, 0
	}
	rest = rest[1:]
	for n < len(rest) && rest[n] != ']' && !strings.HasPrefix(rest[n:], ":]") {
		if rest[n] == '\\' {
			n++
		}
		n++
	}
	if n >= len(rest) {
		return false, final, n
	}
	if rest[n] == ']' || posixClass.MatchString(rest) {
		return false, true, n
	}
	name := strings.TrimPrefix(rest, "^")
	end := strings.IndexAny(name, ":]")
	return !strings.HasPrefix(name[end:], ":]") || utf8.RuneCountInString(name[:end]) > 20, true, n
}

// startsNestedClass reports whether '[' would open a class inside another one.
func (st regexState) startsNestedClass() bool {
	return st.class > 0 && (st.mode == inText || st.mode == inClassStart || st.mode == inNegatedClassStart)
}

// next consumes c and returns false if it closes a group that is not open.
func (st *regexState) next(c byte, pos int) bool {
	switch st.mode {
	case inEscape:
		switch c {
		case 'c':
			st.mode = inControl
		case 'C', 'M':
			st.mode = inControlDash
		default:
			st.mode = inText
		}
		return true
	case inControlDash:
		if c == '-' {
			st.mode = inControl
			return true
		}
	case inControl:
		if c == '\\' {
			st.mode = inEscape
		} else {
			st.mode = inText
		}
		return true
	case inGroupStart:
		if c == '?' {
			st.mode = inGroupType
			return true
		}
	case inGroupType, inGroupOptions:
		if st.nextGroupOption(c) {
			return true
		}
	case inCommentGroup:
		switch c {
		case '\\':
			st.mode = inCommentGroupEscape
		case ')':
			st.mode = inText
		}
		return true
	case inCommentGroupEscape:
		st.mode = inCommentGroup
		return true
	case inLineComment:
		if c == '\n' {
			st.mode, st.comment = inText, -1
		}
		return true
	case inClassStart:
		if c == '^' {
			st.mode = inNegatedClassStart
			return true
		}
		fallthrough
	case inNegatedClassStart:
		if c == ']' { // a literal here
			st.mode = inText
			return true
		}
	}
	st.mode, st.extended, st.negated = inText, false, false
	return st.nextText(c, pos)
}

// nextGroupOption consumes c after '(?' and returns false if it is not part of a comment or options.
func (st *regexState) nextGroupOption(c byte) bool {
	switch {
	case c == '#' && st.mode == inGroupType:
		st.mode, st.group = inCommentGroup, st.group.parent
	case c == '-' || c >= 'a' && c <= 'z':
		if st.mode == inGroupType {
			st.mode, st.extended = inGroupOptions, st.group.extended
		}
		switch c {
		case '-':
			st.negated = true
		case 'x':
			st.extended = !st.negated
		}
	case st.mode == inGroupOptions && (c == ')' || c == ':'):
		group := st.group.parent
		if c == ')' && group.extended != st.extended { // applies to the rest of the enclosing group
			group = &regexGroup{parent: group.parent, depth: group.depth, extended: st.extended}
		} else if c == ':' {
			group = &regexGroup{parent: group, depth: group.depth + 1, extended: st.extended}
		}
		st.mode, st.group, st.extended, st.negated = inText, group, false, false
	default:
		return false
	}
	return true
}

func (st *regexState) nextText(c byte, pos int) bool {
	switch {
	case c == '\\':
		st.mode = inEscape
	case c == '[':
		st.class++
		st.mode = inClassStart
	case st.class > 0:
		if c == ']' {
			st.class--
		}
	case c == '(':
		st.group = &regexGroup{parent: st.group, depth: st.group.depth + 1, extended: st.group.extended}
		st.mode = inGroupStart
	case c == ')':
		if st.group.parent == nil {
			return false
		}
		st.group = st.group.parent
	case c == '#' && st.group.extended:
		st.mode, st.comment = inLineComment, pos
	}
	return true
}
