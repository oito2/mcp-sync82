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

package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oito2/mcp-sync82/internal/config"
	"github.com/oito2/mcp-sync82/internal/store"
)

// TestRecent_ListsNewestEntries verifies the text and JSON output of
// "sync82 recent" for --project, --all and the project named by the
// .sync82.json of the working directory, and that it never records the
// last used project.
func TestRecent_ListsNewestEntries(t *testing.T) {
	vault := seedQueryVault(t)
	if code, _, stderr := runCLI(t, "import", "beta", writeKinds(t, map[string]string{"decisions.md": "## 2026-11-02\n- chose `sqlite`"})); code != 0 {
		t.Fatalf("import beta: %d %s", code, stderr)
	}

	code, out, stderr := runCLI(t, "recent", "--project", "acme")
	if code != 0 || out != "acme/progress[2026-10-01] #1  - installer fixed\n" {
		t.Errorf("recent --project acme = %d, %q, %q", code, out, stderr)
	}
	code, out, _ = runCLI(t, "recent", "--all", "--limit", "1")
	if code != 0 || out != "beta/decisions[2026-11-02] #2  - chose `sqlite`\n" {
		t.Errorf("recent --all --limit 1 = %d, %q; want the newest entry, beta's", code, out)
	}

	ws := t.TempDir()
	if err := os.WriteFile(filepath.Join(ws, ".sync82.json"), []byte(`{"project": "beta", "path": "`+filepath.ToSlash(vault)+`"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(ws)
	code, out, stderr = runCLI(t, "recent", "--json")
	var items []recentItem
	if code != 0 || json.Unmarshal([]byte(out), &items) != nil || len(items) != 1 {
		t.Fatalf("recent --json in a workspace = %d, %q, %q", code, out, stderr)
	}
	if it := items[0]; it.Project != "beta" || it.Subproject != "" || it.Kind != "decisions" || it.EntryID != 2 || it.EntryDate != "2026-11-02" || it.CreatedAt == "" || it.Author != "" || it.FirstLine != "- chose `sqlite`" {
		t.Errorf("JSON item = %+v", it)
	}
	for _, key := range []string{`"project"`, `"subproject"`, `"kind"`, `"entry_id"`, `"entry_date"`, `"created_at"`, `"author"`, `"first_line"`} {
		if !strings.Contains(out, key) {
			t.Errorf("JSON lacks %s: %s", key, out)
		}
	}

	if code, out, _ := runCLI(t, "recent", "--project", "beta", "--since", "2999-01-01"); code != 0 || out != "No entries found.\n" {
		t.Errorf("recent with nothing since = %d, %q", code, out)
	}
	if code, out, _ := runCLI(t, "recent", "--project", "beta", "--since", "2999-01-01", "--json"); code != 0 || out != "[]\n" {
		t.Errorf("recent --json with nothing since = %d, %q; want []", code, out)
	}
	if cfg, err := config.ReadGlobalConfig(); err != nil || cfg.LastProject != "" {
		t.Errorf("recent recorded the last used project: %+v, %v", cfg, err)
	}
}

// writeKinds writes files (name → content) to a new directory and returns
// its path.
func writeKinds(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// TestRecent_Errors verifies the exit codes of "sync82 recent": 2 for
// invalid arguments and for a working directory without .sync82.json, 1
// for an unknown project or a missing vault, and the help text.
func TestRecent_Errors(t *testing.T) {
	seedQueryVault(t)
	t.Chdir(t.TempDir())
	for _, c := range []struct {
		args []string
		code int
		msg  string
	}{
		{[]string{"recent", "acme"}, 2, "recent takes no arguments"},
		{[]string{"recent", "--all", "--project", "acme"}, 2, "either --project or --all"},
		{[]string{"recent", "--subproject", "web"}, 2, "--subproject requires --project"},
		{[]string{"recent", "--all", "--since", "2026-13-01"}, 2, "--since must be a date"},
		{[]string{"recent", "--all", "--limit", "0"}, 2, "--limit must be an integer from 1 to 200"},
		{[]string{"recent", "--all", "--limit", "201"}, 2, "--limit must be an integer from 1 to 200"},
		{[]string{"recent", "--all", "--limit", "x"}, 2, "--limit must be an integer from 1 to 200"},
		{[]string{"recent", "--bogus"}, 2, `unknown option "--bogus"`},
		{[]string{"recent"}, 2, "no .sync82.json in"},
		{[]string{"recent", "--project", "ghost"}, 1, "project ghost not found"},
		{[]string{"recent", "--project", "Bad Name!"}, 1, "Error:"},
		{[]string{"recent", "--all", "--path", filepath.Join(t.TempDir(), "none.db")}, 1, "no vault exists at"},
	} {
		code, _, stderr := runCLI(t, c.args...)
		if code != c.code || !strings.Contains(stderr, c.msg) {
			t.Errorf("%q = %d, stderr %q; want %d with %q", c.args, code, stderr, c.code, c.msg)
		}
	}
	if code, out, _ := runCLI(t, "recent", "--help"); code != 0 || !strings.Contains(out, "Usage: sync82 recent") {
		t.Errorf("recent --help = %d, %q", code, out)
	}
	if code, out, _ := runCLI(t, "help"); code != 0 || !strings.Contains(out, "  recent ") {
		t.Errorf("help lacks recent: %d %q", code, out)
	}
}

// TestRecent_NamesTheAuthor verifies that "sync82 recent" names the MCP
// client that wrote an entry, after its date in the text and as author in
// the JSON report.
func TestRecent_NamesTheAuthor(t *testing.T) {
	vault := seedQueryVault(t)
	ctx := context.Background()
	s, err := store.Open(ctx, vault)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AppendEntry(store.WithAuthor(ctx, "claude-code"), "acme", "", "decisions", "2026-11-03", "## 2026-11-03\n- keep redis"); err != nil {
		t.Fatal(err)
	}
	s.Close()

	code, out, stderr := runCLI(t, "recent", "--project", "acme", "--limit", "1")
	if code != 0 || out != "acme/decisions[2026-11-03, by claude-code] #2  - keep redis\n" {
		t.Errorf("recent = %d, %q, %q", code, out, stderr)
	}
	code, out, _ = runCLI(t, "recent", "--project", "acme", "--limit", "1", "--json")
	var items []recentItem
	if code != 0 || json.Unmarshal([]byte(out), &items) != nil || len(items) != 1 || items[0].Author != "claude-code" {
		t.Errorf("recent --json = %d, %q; want author claude-code", code, out)
	}
}
