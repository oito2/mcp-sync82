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
	"testing"
)

// TestProfile_WriteReadClear verifies that the profile is written,
// replaced, read back with its last writer, kept out of the project
// listings, found by a search with no project scope only, and cleared.
func TestProfile_WriteReadClear(t *testing.T) {
	ctx := context.Background()
	s := newTestStore(t)
	if _, ok, err := s.ReadProfile(ctx); err != nil || ok {
		t.Fatalf("ReadProfile on a new vault = %v, %v; want no profile", ok, err)
	}
	if cleared, err := s.ClearProfile(ctx); err != nil || cleared {
		t.Fatalf("ClearProfile with no profile = %v, %v; want false", cleared, err)
	}
	if _, _, err := s.EnsureProject(ctx, "acme", ""); err != nil {
		t.Fatal(err)
	}
	if err := s.WriteProfile(ctx, "old"); err != nil {
		t.Fatal(err)
	}
	if err := s.WriteProfile(WithAuthor(ctx, "claude-code"), "Answer in Portuguese."); err != nil {
		t.Fatal(err)
	}
	if got, ok, err := s.ReadProfile(ctx); err != nil || !ok || got != "Answer in Portuguese." {
		t.Fatalf("ReadProfile = %q, %v, %v", got, ok, err)
	}

	projects, err := s.ListTopLevelProjects(ctx)
	if err != nil || len(projects) != 1 || projects[0].Name != "acme" {
		t.Errorf("ListTopLevelProjects = %+v, %v; want only acme", projects, err)
	}
	tree, err := s.ProjectTree(ctx)
	if err != nil || len(tree) != 1 || tree[0].Name != "acme" {
		t.Errorf("ProjectTree = %+v, %v; want only acme", tree, err)
	}

	results, _, err := s.SearchText(ctx, SearchOptions{Query: "portuguese", Limit: 10})
	if err != nil || len(results) != 1 || results[0].Project != ProfileProject || results[0].Kind != ProfileKind || results[0].Author != "claude-code" {
		t.Errorf("unscoped search = %+v, %v; want the profile by claude-code", results, err)
	}
	results, _, err = s.SearchText(ctx, SearchOptions{Query: "portuguese", Limit: 10, Scope: SearchScope{Project: "acme"}})
	if err != nil || len(results) != 0 {
		t.Errorf("search scoped to acme = %+v, %v; want no profile", results, err)
	}

	if cleared, err := s.ClearProfile(ctx); err != nil || !cleared {
		t.Fatalf("ClearProfile = %v, %v; want true", cleared, err)
	}
	if _, ok, err := s.ReadProfile(ctx); err != nil || ok {
		t.Errorf("ReadProfile after clearing = %v, %v; want no profile", ok, err)
	}
	if results, _, _ := s.SearchText(ctx, SearchOptions{Query: "portuguese", Limit: 10}); len(results) != 0 {
		t.Errorf("search after clearing = %+v, want nothing", results)
	}
}
