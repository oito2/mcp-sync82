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
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/oito2/mcp-sync82/internal/store"
	"github.com/oito2/mcp-sync82/internal/tools"
)

// Bounds of "sync82 recent --limit": the default and the largest value.
const (
	defaultRecentLimit = 20
	maxRecentLimit     = 200
)

// recentItem is one entry of the "sync82 recent --json" report. Author is
// the MCP client that wrote the entry, "" when unknown.
type recentItem struct {
	Project    string `json:"project"`
	Subproject string `json:"subproject"`
	Kind       string `json:"kind"`
	EntryID    int64  `json:"entry_id"`
	EntryDate  string `json:"entry_date"`
	CreatedAt  string `json:"created_at"`
	Author     string `json:"author"`
	FirstLine  string `json:"first_line"`
}

// RunRecent implements "sync82 recent [--project P [--subproject S] |
// --all] [--since YYYY-MM-DD] [--limit N] [--json] [--path V]": it prints
// the newest active entries, by the time they were written, of the project
// named by --project, of every project with --all, or otherwise of the
// project the .sync82.json in the working directory names (with its vault).
// Each entry is one line "<project>[/<subproject>]/<kind>[<date>] #<id>
// <first line>", with ", by <client>" after the date when the MCP client
// that wrote the entry is known, or, with --json, an object of a JSON
// array. It never
// records the last used project. It returns 0 on success (no entry
// included), 1 on a failure such as a missing vault or project, and 2 on
// invalid arguments.
func RunRecent(ctx context.Context, args []string, deps memoryCmdDeps) int {
	p, err := parseArgs(args, []string{"all", "json"}, []string{"project", "subproject", "since", "limit", "path"})
	if err != nil {
		return commandUsageError(deps.Stderr, "recent", err)
	}
	_, hasProject := p.values["project"]
	_, hasSubproject := p.values["subproject"]
	switch {
	case len(p.positional) > 0:
		return commandUsageError(deps.Stderr, "recent", fmt.Errorf("recent takes no arguments, got %q; name a project with --project", p.positional))
	case p.flags["all"] && (hasProject || hasSubproject):
		return commandUsageError(deps.Stderr, "recent", errors.New("recent takes either --project or --all, not both"))
	case hasSubproject && !hasProject:
		return commandUsageError(deps.Stderr, "recent", errors.New("--subproject requires --project"))
	}
	since := p.values["since"]
	if since != "" {
		if _, err := time.Parse(time.DateOnly, since); err != nil {
			return commandUsageError(deps.Stderr, "recent", fmt.Errorf("--since must be a date as YYYY-MM-DD, got %q", since))
		}
	}
	limit := defaultRecentLimit
	if v, ok := p.values["limit"]; ok {
		if limit, err = strconv.Atoi(v); err != nil || limit < 1 || limit > maxRecentLimit {
			return commandUsageError(deps.Stderr, "recent", fmt.Errorf("--limit must be an integer from 1 to %d, got %q", maxRecentLimit, v))
		}
	}

	var scope store.SearchScope
	vaultPath := deps.Resolver.DBPathOrDefault(p.values["path"])
	if !p.flags["all"] {
		target := tools.ContextArgs{Project: p.values["project"], Subproject: p.values["subproject"], Path: p.values["path"]}
		if !hasProject {
			wd, err := os.Getwd()
			if err != nil {
				fmt.Fprintf(deps.Stderr, "Error: working directory: %v\n", err)
				return 1
			}
			target.WorkspaceRoot = wd
		}
		rctx := deps.Resolver.Resolve(target)
		switch {
		case rctx.Problem != "":
			fmt.Fprintf(deps.Stderr, "Error: %s\n", cliWording.Replace(rctx.Problem))
			return 1
		case !rctx.OK:
			return commandUsageError(deps.Stderr, "recent", fmt.Errorf("no .sync82.json in %s names a project: pass --project, or --all for every project", target.WorkspaceRoot))
		}
		scope = store.SearchScope{Project: rctx.Project, Subproject: rctx.Subproject}
		vaultPath = rctx.DBPath
	}

	s, err := deps.Stores.GetExisting(ctx, vaultPath)
	if errors.Is(err, store.ErrVaultNotFound) {
		fmt.Fprintf(deps.Stderr, "Error: no vault exists at %s\n", vaultPath)
		return 1
	}
	if err != nil {
		fmt.Fprintf(deps.Stderr, "Error: open vault: %v\n", err)
		return 1
	}
	entries, err := s.RecentEntries(ctx, scope, since, limit)
	if errors.Is(err, store.ErrNotFound) {
		fmt.Fprintf(deps.Stderr, "Error: project %s not found in %s\n", tools.FormatLabel(scope.Project, scope.Subproject), vaultPath)
		return 1
	}
	if err != nil {
		fmt.Fprintf(deps.Stderr, "Error: %v\n", err)
		return 1
	}

	if p.flags["json"] {
		items := make([]recentItem, len(entries))
		for i, e := range entries {
			items[i] = recentItem{
				Project: e.Project, Subproject: e.Subproject, Kind: e.Kind, EntryID: e.ID,
				EntryDate: e.EntryDate, CreatedAt: e.CreatedAt, Author: e.Author, FirstLine: tools.EntryPreview(e.Body),
			}
		}
		out, err := json.MarshalIndent(items, "", "  ")
		if err != nil {
			fmt.Fprintf(deps.Stderr, "Error: encode report: %v\n", err)
			return 1
		}
		fmt.Fprintln(deps.Stdout, string(out))
		return 0
	}
	if len(entries) == 0 {
		fmt.Fprintln(deps.Stdout, "No entries found.")
		return 0
	}
	for _, e := range entries {
		date := e.EntryDate
		if date == "" {
			date = "undated"
		}
		if e.Author != "" {
			date += ", by " + e.Author
		}
		fmt.Fprintf(deps.Stdout, "%s/%s[%s] #%d  %s\n", tools.FormatLabel(e.Project, e.Subproject), e.Kind, date, e.ID, tools.EntryPreview(e.Body))
	}
	return 0
}
