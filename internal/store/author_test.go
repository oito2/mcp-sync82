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

package store

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

// TestSanitizeAuthor checks that SanitizeAuthor trims a client name, joins
// its white space, drops non-printable characters and the characters that
// would end a marker attribute, and cuts it to maxAuthorRunes characters.
func TestSanitizeAuthor(t *testing.T) {
	for _, tc := range []struct{ name, in, want string }{
		{"plain", "claude-code", "claude-code"},
		{"trimmed and joined", "  Visual\tStudio \n Code  ", "Visual Studio Code"},
		{"control and format characters", "cur\x00sor\u200b\x1b[1m", "cursor[1m"},
		{"marker breakers", `a"b<c>d\e`, "abcde"},
		{"invalid UTF-8", "ze\xffd", "zed"},
		{"only spaces", " \t ", ""},
		{"accents kept", "Éditeur ação", "Éditeur ação"},
		{"cut", strings.Repeat("é", 70), strings.Repeat("é", maxAuthorRunes)},
		{"cut before a space", strings.Repeat("a", 63) + " b", strings.Repeat("a", 63)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := SanitizeAuthor(tc.in); got != tc.want {
				t.Errorf("SanitizeAuthor(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

// TestAuthor_RecordedByEveryWritePath checks that each write records the
// author of its context: appended entries, documents (last writer wins),
// replaced and superseded entries (the editor becomes the author), archive
// summaries, and rewrites of a whole log, which keep the author of every
// unchanged entry. A context without an author records none, and search
// and recent entries report the author.
func TestAuthor_RecordedByEveryWritePath(t *testing.T) {
	ctx := context.Background()
	alice, bob := WithAuthor(ctx, "alice"), WithAuthor(ctx, "bob")
	s := newTestStore(t)
	if _, _, err := s.EnsureProject(ctx, "acme", ""); err != nil {
		t.Fatal(err)
	}
	authors := func(kind string) map[string]string {
		t.Helper()
		entries, err := s.ReadEntries(ctx, "acme", "", kind, true)
		if err != nil {
			t.Fatal(err)
		}
		out := make(map[string]string, len(entries))
		for _, e := range entries {
			out[e.Body] = e.Author
		}
		return out
	}

	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(s.AppendEntry(alice, "acme", "", "progress", "2026-01-01", "one"))
	must(s.AppendEntry(ctx, "acme", "", "progress", "2026-01-02", "two"))
	must(s.AppendEntry(alice, "acme", "", "progress", "2026-01-03", "three"))
	if got := authors("progress"); got["one"] != "alice" || got["two"] != "" || got["three"] != "alice" {
		t.Fatalf("appended authors = %v, want alice, none, alice", got)
	}

	// A rewrite keeps the author of unchanged entries and credits the
	// writer with the changed and new ones; a repeated body lends its
	// author once.
	must(s.ReplaceAllEntries(bob, "acme", "", "progress", []EntrySection{
		{Date: "2026-01-01", Body: "one"},
		{Date: "2026-01-02", Body: "two"},
		{Date: "2026-01-03", Body: "three, fixed"},
		{Date: "2026-01-04", Body: "four"},
	}))
	if got := authors("progress"); got["one"] != "alice" || got["two"] != "" || got["three, fixed"] != "bob" || got["four"] != "bob" {
		t.Fatalf("authors after a rewrite = %v, want alice, none, bob, bob", got)
	}

	entries, _ := s.ReadEntries(ctx, "acme", "", "progress", false)
	must(s.UpdateEntry(bob, "acme", "", "progress", entries[0].ID, "one, edited", nil))
	if e, err := s.ReadEntry(ctx, "acme", "", "progress", entries[0].ID); err != nil || e.Author != "bob" {
		t.Fatalf("edited entry = %+v, %v; want author bob", e, err)
	}
	newID, err := s.SupersedeEntry(alice, "acme", "", "progress", entries[1].ID, "2026-01-05", "two, superseded",
		func(old string, _ int64) string { return old + " (superseded)" })
	must(err)
	if e, err := s.ReadEntry(ctx, "acme", "", "progress", newID); err != nil || e.Author != "alice" {
		t.Fatalf("superseding entry = %+v, %v; want author alice", e, err)
	}
	if e, err := s.ReadEntry(ctx, "acme", "", "progress", entries[1].ID); err != nil || e.Author != "" {
		t.Fatalf("superseded entry = %+v, %v; want its own author kept", e, err)
	}

	_, err = s.ArchiveEntries(bob, "acme", "", "progress", "2026-01-02", func(ArchiveResult) (string, string, error) {
		return "2026-02-01", "summary", nil
	})
	must(err)
	if got := authors("progress"); got["summary"] != "bob" {
		t.Fatalf("archive summary author = %q, want bob", got["summary"])
	}

	must(s.WriteDocument(alice, "acme", "", "memory", "first"))
	must(s.WriteKinds(bob, "acme", "", []KindWrite{{Kind: "memory", Document: new("second")}}))
	results, _, err := s.SearchText(ctx, SearchOptions{Query: "second", Limit: 10})
	if err != nil || len(results) != 1 || results[0].Author != "bob" {
		t.Fatalf("document search = %+v, %v; want author bob, the last writer", results, err)
	}
	must(s.WriteDocument(ctx, "acme", "", "memory", "third"))
	results, _, _ = s.SearchText(ctx, SearchOptions{Query: "third", Limit: 10})
	if len(results) != 1 || results[0].Author != "" {
		t.Fatalf("document written without an author = %+v, want no author", results)
	}

	results, _, err = s.SearchText(ctx, SearchOptions{Query: "four", Limit: 10, Mode: SearchExact})
	if err != nil || len(results) != 1 || results[0].Author != "bob" {
		t.Fatalf("entry search = %+v, %v; want author bob", results, err)
	}
	recent, err := s.RecentEntries(ctx, SearchScope{Project: "acme"}, "", 1)
	if err != nil || len(recent) != 1 || recent[0].Author != "bob" {
		t.Fatalf("RecentEntries = %+v, %v; want the archive summary by bob", recent, err)
	}
}

// TestMigrate_V5AddsAuthorsAndOlderBinariesRefuseIt opens a vault at schema
// version 4 and checks that version 5 keeps every row with its id, with no
// author, records authors afterwards, and that a sync82 that only knows
// version 4 then refuses the vault with ErrSchemaTooNew.
func TestMigrate_V5AddsAuthorsAndOlderBinariesRefuseIt(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "vault.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	stmts := append([]string{migrationsTableDDL}, schemaV1...)
	stmts = append(append(append(stmts, lowercaseNamesV2...), fullTextSearchV3...), idsNeverReusedV4...)
	stmts = append(stmts,
		`INSERT INTO schema_migrations (version, applied_at) VALUES (1, 'x'), (2, 'x'), (3, 'x'), (4, 'x')`,
		`INSERT INTO projects (id, name, parent_id, created_at) VALUES (1, 'acme', NULL, 'x')`,
		`INSERT INTO documents (project_id, kind, content, updated_at) VALUES (1, 'memory', 'Decisão antiga', 'x')`,
		`INSERT INTO entries (id, project_id, kind, entry_date, body, archived, created_at, position) VALUES
			(3, 1, 'decisions', '2026-01-01', 'sessão um', 0, 'x', 0),
			(9, 1, 'decisions', '2026-01-02', 'drop redis', 1, 'x', 1)`,
	)
	for _, stmt := range stmts {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	s, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	entries, err := s.ReadEntries(ctx, "acme", "", "decisions", true)
	if err != nil || len(entries) != 2 || entries[0].ID != 3 || entries[1].ID != 9 || !entries[1].Archived {
		t.Fatalf("entries after migration = %+v, %v; want ids 3 and 9, 9 archived", entries, err)
	}
	for _, e := range entries {
		if e.Author != "" {
			t.Errorf("entry %d has author %q after the migration, want none", e.ID, e.Author)
		}
	}
	results, _, err := s.SearchText(ctx, SearchOptions{Query: "decisao", Limit: 10})
	if err != nil || len(results) != 1 || results[0].Author != "" {
		t.Errorf("document search after migration = %+v, %v; want one result with no author", results, err)
	}
	if err := s.AppendEntry(WithAuthor(ctx, "zed"), "acme", "", "decisions", "2026-01-03", "keep redis"); err != nil {
		t.Fatal(err)
	}
	entries, _ = s.ReadEntries(ctx, "acme", "", "decisions", false)
	if last := entries[len(entries)-1]; last.Author != "zed" || last.ID <= 9 {
		t.Errorf("new entry = %+v, want author zed and an id above 9", last)
	}
	assertFTSIntegrity(t, s)
	s.Close()

	saved := migrations
	migrations = migrations[:4]
	t.Cleanup(func() { migrations = saved })
	if _, err := Open(ctx, path); !errors.Is(err, ErrSchemaTooNew) {
		t.Fatalf("Open by a sync82 that knows version 4: err = %v, want ErrSchemaTooNew", err)
	}
}
