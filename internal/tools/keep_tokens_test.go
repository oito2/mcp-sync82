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
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/oito2/mcp-sync82/internal/store"
)

// TestKeepTokens_Classes verifies each token class keepTokens extracts, and
// the prose it leaves out.
func TestKeepTokens_Classes(t *testing.T) {
	for _, c := range []struct {
		name, body string
		want       []string
	}{
		{"code span", "ran `go test -race ./...` twice", []string{"`go test -race ./...`"}},
		{"url", "see https://github.com/oito2/mcp-sync82/pull/9.", []string{"https://github.com/oito2/mcp-sync82/pull/9"}},
		{"file name", "edited config.json and go.mod", []string{"config.json", "go.mod"}},
		{"paths", "moved internal/store/search.go to ./old/ and ~/notes, cleaned internal/tools/", []string{"internal/store/search.go", "./old/", "~/notes", "internal/tools/"}},
		{"windows path", `wrote C:\Users\me\app\config`, []string{`C:\Users\me\app\config`}},
		{"prose slash", "use and/or, en/pt-br", nil},
		{"versions", "bumped go-sdk from v1.8.0 to v1.9.0 and Go 1.27", []string{"v1.8.0", "v1.9.0", "1.27"}},
		{"sha", "fixed in 5586f0f, merged a6e937f87440453759a4f21604ee9640372d350d", []string{"5586f0f", "a6e937f87440453759a4f21604ee9640372d350d"}},
		{"not a sha", "decade 2026111 and deadbeefcafe", nil},
		{"issue", "closes #9 and #123", []string{"#9", "#123"}},
		{"identifiers", "call load_project_context, set MCP_PUBLISHER_VERSION, use writeServers and AtomicWriteFile via fsutil.AtomicWriteFile", []string{"load_project_context", "MCP_PUBLISHER_VERSION", "writeServers", "AtomicWriteFile", "fsutil.AtomicWriteFile"}},
		{"plain prose", "## 2026-11-24\nFixed the search. Nothing else; MCP and Go are fine.", nil},
	} {
		got, truncated := keepTokens([]string{c.body})
		if !slices.Equal(got, c.want) || truncated {
			t.Errorf("%s: keepTokens(%q) = %q, %v; want %q, false", c.name, c.body, got, truncated, c.want)
		}
	}
}

// TestKeepTokens_OrderDedupCRLFAndCodeBlocks verifies first-seen order across
// bodies, one copy of each token, CRLF line ends, and that a fenced code
// block yields the identifiers inside it but not its fences.
func TestKeepTokens_OrderDedupCRLFAndCodeBlocks(t *testing.T) {
	bodies := []string{
		"## 2026-01-02\r\n- changed `backupConfig` in installer.go\r\n- see #9\r\n",
		"## 2026-01-03\n```go\nfsutil.AtomicWriteFile(path, data, perm)\n```\n- installer.go again, #9 again, then #10",
	}
	want := []string{"`backupConfig`", "installer.go", "#9", "fsutil.AtomicWriteFile", "#10"}
	if got, truncated := keepTokens(bodies); !slices.Equal(got, want) || truncated {
		t.Errorf("keepTokens = %q, %v; want %q, false", got, truncated, want)
	}
}

// TestKeepTokens_Caps verifies the count and size caps, and that hitting
// either reports truncated.
func TestKeepTokens_Caps(t *testing.T) {
	var many []string
	for i := range maxKeepTokens + 5 {
		many = append(many, fmt.Sprintf("file_%d", i))
	}
	got, truncated := keepTokens([]string{strings.Join(many, " ")})
	if len(got) != maxKeepTokens || !truncated {
		t.Errorf("count cap: %d tokens, truncated %v; want %d, true", len(got), truncated, maxKeepTokens)
	}

	long := strings.Repeat("a", 70)
	var big []string
	for i := range 80 {
		big = append(big, fmt.Sprintf("`%s%02d`", long, i))
	}
	got, truncated = keepTokens([]string{strings.Join(big, " ")})
	size := 0
	for _, tok := range got {
		size += len(tok)
	}
	if size > maxKeepTokenBytes || !truncated || len(got) == 0 {
		t.Errorf("size cap: %d tokens, %d bytes, truncated %v; want at most %d bytes, true", len(got), size, truncated, maxKeepTokenBytes)
	}
}

// TestFormatArchiveDryRun_ListsFacts verifies the whole dry-run report with
// its facts line, and that a report whose entries mention none has no
// facts line.
func TestFormatArchiveDryRun_ListsFacts(t *testing.T) {
	entries := []store.Entry{
		{ID: 1, EntryDate: "2026-01-02", Body: "## 2026-01-02\n- bumped go-sdk to v1.9.0 in go.mod (#9)"},
		{ID: 2, EntryDate: "2026-01-03", Body: "## 2026-01-03\n- fixed `writeServers`, commit 5586f0f"},
	}
	want := "Dry run — nothing was changed. Would archive 2 entries from acme/progress (from 2026-01-02 to 2026-01-03):\n" +
		"- [2026-01-02] entry 1: - bumped go-sdk to v1.9.0 in go.mod (#9)\n" +
		"- [2026-01-03] entry 2: - fixed `writeServers`, commit 5586f0f\n" +
		"Facts mentioned in these entries (keep them in the summary): v1.9.0, go.mod, #9, `writeServers`, 5586f0f\n" +
		"To keep what they say, read them with read_memory and pass a summary when archiving."
	if got := formatArchiveDryRun(entries, "acme/progress", 90, false); got != want {
		t.Errorf("report:\n%s\nwant:\n%s", got, want)
	}

	plain := []store.Entry{{ID: 1, EntryDate: "2026-01-02", Body: "## 2026-01-02\n- a quiet day"}}
	if got := formatArchiveDryRun(plain, "acme/progress", 90, true); strings.Contains(got, "Facts mentioned") {
		t.Errorf("report without facts has a facts line:\n%s", got)
	}
}
