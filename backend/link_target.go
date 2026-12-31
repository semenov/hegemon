package main

import (
	"regexp"
	"strings"
)

// Where a Markdown link or picture leads. The apps have the same rule (LinkTarget.swift, LinkTarget.kt): what they ask for has to be
// what's found here in the text. All read protocol/links.json in their tests.

const (
	linkBlank = " \t\r\n"
	linkPunct = "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~"
)

var (
	linkTitle = regexp.MustCompile(`[ \t]+(?:"[^"]*"|'[^']*')$`)
	linkFile  = regexp.MustCompile(`\.[A-Za-z0-9]{1,10}(?:#L\d+(?:-L?\d+)?|:\d+(?:-\d+)?(?::\d+)?)?$`)
	linkPlace = regexp.MustCompile(`^(?:/|~/|\.\.?/|file:/)`)
)

// linkTarget reads what follows "](": the target, and how long it is with its closing bracket. First as CommonMark has it: in <...>, or
// without spaces and with its brackets in pairs, and a title after it. Else a path written as it is: agents write
// /Users/x/Library/Application Support/a.png so.
func linkTarget(s string) (src string, size int, ok bool) {
	i := skipBlank(s, 0)
	if i < len(s) && s[i] == '<' {
		for j := i + 1; j < len(s) && s[j] != '\n'; j++ {
			if s[j] == '\\' {
				j++
			} else if s[j] == '>' {
				size, ok = linkEnd(s, j+1)
				src = unescapeLink(s[i+1:j], false)
				return src, size, ok && src != ""
			}
		}
		return "", 0, false
	}
	depth, j := 0, i
	for ; j < len(s) && !strings.ContainsRune(linkBlank, rune(s[j])); j++ {
		if s[j] == '\\' && j+1 < len(s) && strings.IndexByte(linkPunct, s[j+1]) >= 0 {
			j++
		} else if s[j] == '(' {
			depth++
		} else if s[j] == ')' {
			if depth--; depth < 0 {
				break
			}
		}
	}
	if j > i && depth <= 0 {
		if size, ok = linkEnd(s, j); ok {
			return unescapeLink(s[i:j], false), size, true
		}
	}
	return pathAsIs(s)
}

// pathAsIs: up to the bracket that closes the link, or, if those in the name have no pair, the first one after a file's extension.
func pathAsIs(s string) (string, int, bool) {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if i := strings.Index(s, "]("); i >= 0 {
		s = s[:i] // the next link
	}
	depth, loose, looseSize := 0, "", 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '(':
			depth++
		case ')':
			src := strings.Trim(s[:i], linkBlank)
			src = unescapeLink(strings.Trim(linkTitle.ReplaceAllString(src, ""), linkBlank), true)
			file := linkFile.MatchString(src) && !strings.Contains(src, "://") || strings.HasPrefix(src, "file:/") && linkFile.MatchString(src)
			if depth--; depth < 0 {
				if file || linkPlace.MatchString(src) {
					return src, i + 1, true
				}
				return loose, looseSize, looseSize > 0
			}
			if file && looseSize == 0 {
				loose, looseSize = src, i+1
			}
		}
	}
	return loose, looseSize, looseSize > 0
}

func skipBlank(s string, i int) int {
	for i < len(s) && strings.IndexByte(linkBlank, s[i]) >= 0 {
		i++
	}
	return i
}

// linkEnd: what may stand after a target, a title and the closing bracket.
func linkEnd(s string, at int) (int, bool) {
	i := skipBlank(s, at)
	if i > at && i < len(s) && (s[i] == '"' || s[i] == '\'') {
		n := strings.IndexByte(s[i+1:], s[i])
		if n < 0 {
			return 0, false
		}
		i = skipBlank(s, i+n+2)
	}
	return i + 1, i < len(s) && s[i] == ')'
}

// unescapeLink takes the backslashes off; `spaces`: before a space too, as a shell has it.
func unescapeLink(s string, spaces bool) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) && (strings.IndexByte(linkPunct, s[i+1]) >= 0 || spaces && s[i+1] == ' ') {
			i++
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

var linkOpens = regexp.MustCompile(`(!?)\[([^\]]*)\]\(`)

// linkNames puts a link's name in its place: for a line of plain text.
func linkNames(s string) string {
	var b strings.Builder
	for {
		m := linkOpens.FindStringSubmatchIndex(s)
		if m == nil {
			return b.String() + s
		}
		if _, n, ok := linkTarget(s[m[1]:]); ok {
			b.WriteString(s[:m[0]] + s[m[4]:m[5]])
			s = s[m[1]+n:]
		} else {
			b.WriteString(s[:m[1]])
			s = s[m[1]:]
		}
	}
}
