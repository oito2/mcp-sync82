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
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oito2/mcp-sync82/internal/store"
)

// TestUpdateProfileTool_Validate checks that exactly one of content and
// clear is required, that blank content is refused and that content is
// capped at maxProfileSize bytes.
func TestUpdateProfileTool_Validate(t *testing.T) {
	tool := &UpdateProfileTool{}
	for name, args := range map[string]map[string]any{
		"neither":   {},
		"both":      {"content": "x", "clear": true},
		"blank":     {"content": " \n "},
		"too large": {"content": strings.Repeat("a", maxProfileSize+1)},
		"unknown":   {"content": "x", "project": "acme"},
	} {
		if _, err := tool.Validate(mustJSON(t, args)); err == nil {
			t.Errorf("%s: Validate(%v) succeeded, want an error", name, args)
		}
	}
	for name, args := range map[string]map[string]any{
		"content at the cap": {"content": strings.Repeat("a", maxProfileSize)},
		"clear":              {"clear": true},
	} {
		if _, err := tool.Validate(mustJSON(t, args)); err != nil {
			t.Errorf("%s: Validate: %v", name, err)
		}
	}
}

// TestUpdateProfileTool_SavesInTheDefaultVault verifies that the profile is
// saved in the default vault, that load_project_context adds it as the
// last section, with the precedence line, even for a project whose
// .sync82.json names another vault, that include_profile: false leaves it
// out, and that clearing removes it.
func TestUpdateProfileTool_SavesInTheDefaultVault(t *testing.T) {
	r, mgr := newToolTestEnv(t)
	ctx := context.Background()

	other := filepath.Join(t.TempDir(), "other.db")
	os2, err := mgr.Get(ctx, other)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := os2.EnsureProject(ctx, "acme", ""); err != nil {
		t.Fatal(err)
	}
	if err := os2.WriteDocument(ctx, "acme", "", "memory", "acme state"); err != nil {
		t.Fatal(err)
	}
	ws := t.TempDir()
	if err := os.WriteFile(filepath.Join(ws, ".sync82.json"), []byte(`{"project": "acme", "path": "`+filepath.ToSlash(other)+`"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	update := &UpdateProfileTool{Resolver: r, Stores: mgr}
	if text := runTool(t, update, map[string]any{"content": "  Answer in Portuguese.\n"}).Text; !strings.HasPrefix(text, "Profile saved (21 bytes") {
		t.Errorf("update_profile = %q", text)
	}
	def, err := mgr.Get(ctx, r.DefaultDBPath)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok, err := def.ReadProfile(ctx); err != nil || !ok || got != "Answer in Portuguese." {
		t.Fatalf("default vault profile = %q, %v, %v", got, ok, err)
	}
	if _, ok, _ := os2.ReadProfile(ctx); ok {
		t.Error("the profile was written to the workspace's vault, want the default vault")
	}

	load := &LoadProjectContextTool{Resolver: r, Stores: mgr}
	text := runTool(t, load, map[string]any{"workspace_root": ws}).Text
	want := "acme state\n\n---\n\n" + profileHeading + "\n\n" + profilePrecedence + "\n\nAnswer in Portuguese."
	if !strings.HasSuffix(text, want) {
		t.Errorf("context should end with the profile section %q, got:\n%s", want, text)
	}
	if text := runTool(t, load, map[string]any{"workspace_root": ws, "include_profile": false}).Text; strings.Contains(text, "Profile") {
		t.Errorf("include_profile false should leave the profile out, got:\n%s", text)
	}

	if text := runTool(t, update, map[string]any{"clear": true}).Text; text != "Profile cleared." {
		t.Errorf("clear = %q", text)
	}
	if text := runTool(t, update, map[string]any{"clear": true}).Text; text != "There is no profile to clear." {
		t.Errorf("second clear = %q", text)
	}
	if text := runTool(t, load, map[string]any{"workspace_root": ws}).Text; strings.Contains(text, "Profile") {
		t.Errorf("a cleared profile should not show, got:\n%s", text)
	}
}

// TestUpdateProfileTool_ClearNeverCreatesAVault verifies that clearing the
// profile of a vault that does not exist reports there is none and leaves
// no vault file behind, while saving one creates the vault.
func TestUpdateProfileTool_ClearNeverCreatesAVault(t *testing.T) {
	r, mgr := newToolTestEnv(t)
	update := &UpdateProfileTool{Resolver: r, Stores: mgr}
	path := filepath.Join(t.TempDir(), "new.db")
	if text := runTool(t, update, map[string]any{"clear": true, "path": path}).Text; text != "There is no profile to clear." {
		t.Errorf("clear on a missing vault = %q", text)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("clear created the vault: %v", err)
	}
	runTool(t, update, map[string]any{"content": "x", "path": path})
	if _, err := os.Stat(path); err != nil {
		t.Errorf("saving the profile should create the vault: %v", err)
	}
}

// TestProfile_ContextWithoutProjectContent verifies that a project with no
// content yet still gets the profile section after its placeholder, and
// that the context resource includes the profile like the tool.
func TestProfile_ContextWithoutProjectContent(t *testing.T) {
	r, mgr := newToolTestEnv(t)
	ctx := context.Background()
	s, err := mgr.Get(ctx, r.DefaultDBPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.EnsureProject(ctx, "acme", ""); err != nil {
		t.Fatal(err)
	}
	if err := s.WriteProfile(ctx, "Use metric units."); err != nil {
		t.Fatal(err)
	}
	load := &LoadProjectContextTool{Resolver: r, Stores: mgr}
	text := runTool(t, load, map[string]any{"project": "acme"}).Text
	if !strings.HasPrefix(text, "# Context: acme\n\n(no content yet)\n\n---\n\n"+profileHeading) || !strings.HasSuffix(text, "Use metric units.") {
		t.Errorf("context = %q", text)
	}
	res := &Resources{Resolver: r, Stores: mgr}
	if got, err := res.Read(ctx, "sync82://projects/acme/context"); err != nil || got != text {
		t.Errorf("resource = %q, %v; want the tool's %q", got, err, text)
	}
}

// TestProfile_HiddenAndReserved verifies that the profile project never
// shows in list_projects, check_project_health all_projects or the resource
// list, that "_profile" is refused as a project name, and that
// search_memory labels a profile match "profile" when no project is given
// and leaves it out of a project's search.
func TestProfile_HiddenAndReserved(t *testing.T) {
	r, mgr := newToolTestEnv(t)
	ctx := context.Background()
	s, err := mgr.Get(ctx, r.DefaultDBPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.EnsureProject(ctx, "acme", ""); err != nil {
		t.Fatal(err)
	}
	if err := s.WriteDocument(ctx, "acme", "", "memory", "acme uses tabs"); err != nil {
		t.Fatal(err)
	}
	if err := s.WriteProfile(ctx, "I prefer tabs."); err != nil {
		t.Fatal(err)
	}

	if text := runTool(t, &ListProjectsTool{Resolver: r, Stores: mgr}, map[string]any{}).Text; strings.Contains(text, "_profile") || !strings.Contains(text, "acme") {
		t.Errorf("list_projects = %q", text)
	}
	if text := runTool(t, &CheckProjectHealthTool{Resolver: r, Stores: mgr}, map[string]any{"all_projects": true}).Text; strings.Contains(text, "_profile") {
		t.Errorf("check_project_health all_projects = %q", text)
	}
	list, err := (&Resources{Resolver: r, Stores: mgr}).List(ctx)
	if err != nil || len(list) != 1 {
		t.Errorf("resources = %+v, %v; want only acme's", list, err)
	}

	for _, tc := range []struct {
		tool Tool
		args map[string]any
	}{
		{&CreateProjectTool{Resolver: r, Stores: mgr}, map[string]any{"project": "_profile"}},
		{&ReadMemoryTool{Resolver: r, Stores: mgr}, map[string]any{"project": "_profile", "filename": "profile"}},
		{&WriteMemoryTool{Resolver: r, Stores: mgr}, map[string]any{"project": "_profile", "filename": "profile", "content": "x"}},
		{&LoadProjectContextTool{Resolver: r, Stores: mgr}, map[string]any{"project": "_profile"}},
		{&SearchMemoryTool{Resolver: r, Stores: mgr}, map[string]any{"project": "_profile", "query": "tabs"}},
		{&DeleteProjectTool{Resolver: r, Stores: mgr}, map[string]any{"project": "_profile", "confirm": true}},
		{&ExportMemoryTool{Resolver: r, Stores: mgr}, map[string]any{"project": "_profile", "output_dir": t.TempDir()}},
	} {
		parsed, err := tc.tool.Validate(mustJSON(t, tc.args))
		if err != nil {
			continue
		}
		result, err := tc.tool.Execute(ctx, parsed)
		if err == nil && !result.IsError {
			t.Errorf("%s accepted project \"_profile\": %q", tc.tool.Name(), result.Text)
		}
	}
	if _, err := (&Resources{Resolver: r, Stores: mgr}).Read(ctx, "sync82://projects/_profile/context"); err == nil {
		t.Error("the _profile context resource was served")
	}

	search := &SearchMemoryTool{Resolver: r, Stores: mgr}
	text := runTool(t, search, map[string]any{"query": "tabs"}).Text
	if !strings.Contains(text, "profile:1  I prefer tabs.") || !strings.Contains(text, "acme/memory:1  acme uses tabs") {
		t.Errorf("unscoped search = %q", text)
	}
	var report searchReport
	if err := json.Unmarshal([]byte(runTool(t, search, map[string]any{"query": "tabs", "format": "json"}).Text), &report); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, hit := range report.Results {
		found = found || (hit.Project == store.ProfileProject && hit.File == store.ProfileKind)
	}
	if !found {
		t.Errorf("JSON results lack the profile: %+v", report.Results)
	}
	if text := runTool(t, search, map[string]any{"query": "tabs", "project": "acme"}).Text; strings.Contains(text, "profile") {
		t.Errorf("a project's search should leave the profile out: %q", text)
	}
}
