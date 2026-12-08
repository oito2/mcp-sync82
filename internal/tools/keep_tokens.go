// Copyright (C) 2026  OITO2
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package tools

import (
	"regexp"
	"strings"
)

// Bounds of keepTokens' result: at most maxKeepTokens tokens, whose lengths
// add up to at most maxKeepTokenBytes bytes.
const (
	maxKeepTokens     = 100
	maxKeepTokenBytes = 4096
)

// keepTokenPattern matches, at each position, the first of these token
// classes that applies: a backtick code span on one line, a URL, a file
// name with a known extension, a path-like run of names joined by "/" or
// "\" (with a Windows drive letter, if any), a version, a package-qualified name (pkg.Func), an identifier in
// snake_case or SCREAMING_CASE, a camelCase or PascalCase identifier with
// an inner capital, a run of 7 to 40 hex digits, or an issue reference.
var keepTokenPattern = regexp.MustCompile(strings.Join([]string{
	"`[^`\n]{1,80}`",
	`https?://[^\s<>()"'` + "`" + `]+`,
	`\b[\w-]+(?:\.[\w-]+)*\.(?:go|md|json|jsonc|ya?ml|toml|sh|ps1|py|js|ts|sql|db|txt|html|css|mod|sum|lock|png|svg|mcpb|exe)\b`,
	`(?:\b[A-Za-z]:)?[~.]?[\w.-]*(?:[/\\][\w.-]+)+[/\\]?`,
	`\bv?\d+\.\d+(?:\.\d+)?\b`,
	`\b[a-z][a-z0-9]*\.[A-Z]\w*\b`,
	`\b[A-Za-z][A-Za-z0-9]*(?:_[A-Za-z0-9]+)+\b`,
	`\b[a-z]+[A-Z][A-Za-z0-9]*\b`,
	`\b[A-Z][a-z0-9]+[A-Z][A-Za-z0-9]*\b`,
	`\b[0-9a-f]{7,40}\b`,
	`#\d+\b`,
}, "|"))

// hexDigitsOnly and hexLettersOnly tell a run of hex characters that is
// only digits (a number) or only letters (a word) from a commit SHA.
var (
	hexDigitsOnly  = regexp.MustCompile(`^[0-9]+$`)
	hexLettersOnly = regexp.MustCompile(`^[a-f]+$`)
	hexRun         = regexp.MustCompile(`^[0-9a-f]{7,40}$`)
)

// keepTokens returns the exact facts bodies mention that a summary of them
// should keep: code spans, URLs, file names and paths, versions, commit
// SHAs, issue references and code identifiers (see keepTokenPattern). They
// come in the order they first appear, each once, at most maxKeepTokens of
// them and maxKeepTokenBytes bytes in all. truncated reports that more were
// found.
func keepTokens(bodies []string) (tokens []string, truncated bool) {
	seen := map[string]bool{}
	size := 0
	for _, body := range bodies {
		for _, tok := range keepTokenPattern.FindAllString(strings.ReplaceAll(body, "\r\n", "\n"), -1) {
			tok = strings.TrimRight(tok, ".,;:!?")
			if !isKeepToken(tok) || seen[tok] {
				continue
			}
			if len(tokens) == maxKeepTokens || size+len(tok) > maxKeepTokenBytes {
				return tokens, true
			}
			seen[tok] = true
			size += len(tok)
			tokens = append(tokens, tok)
		}
	}
	return tokens, false
}

// isKeepToken reports whether tok, a match of keepTokenPattern, is a fact
// worth keeping: a run of hex characters only when it holds both digits
// and letters (a commit SHA, not a number or a word), and a path-like run
// only when it looks like a path — it starts with "/", "~", "." or a drive
// letter, ends
// with a separator, has two separators or more, or its last name has an
// extension — so prose such as "and/or" is left out.
func isKeepToken(tok string) bool {
	switch {
	case tok == "" || tok == "`" || tok == "``":
		return false
	case hexRun.MatchString(tok):
		return !hexDigitsOnly.MatchString(tok) && !hexLettersOnly.MatchString(tok)
	case strings.HasPrefix(tok, "`") || strings.Contains(tok, "://"):
		return true
	case strings.ContainsAny(tok, `/\`):
		if strings.ContainsAny(tok[:1], `/~.`) || strings.HasPrefix(tok[1:], `:`) || strings.ContainsAny(tok[len(tok)-1:], `/\`) {
			return true
		}
		if strings.Count(tok, "/")+strings.Count(tok, `\`) >= 2 {
			return true
		}
		last := tok[strings.LastIndexAny(tok, `/\`)+1:]
		return strings.Contains(strings.Trim(last, "."), ".")
	}
	return true
}
