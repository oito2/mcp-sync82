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
	"errors"
	"fmt"
	"strings"

	"github.com/oito2/mcp-sync82/internal/store"
)

// maxProfileSize is the most bytes the profile's content may take.
const maxProfileSize = 8 << 10

// UpdateProfileTool implements update_profile: replace or clear the
// profile, the user's defaults across projects, kept in the default vault
// (or the vault named by path) whatever the current project is.
type UpdateProfileTool struct {
	Resolver *Resolver
	Stores   *store.Manager
}

// updateProfileArgs holds the decoded arguments of the update_profile
// tool; its JSON tags match the property names declared in InputSchema.
type updateProfileArgs struct {
	Content string `json:"content,omitempty"`
	Clear   bool   `json:"clear,omitempty"`
	Path    string `json:"path,omitempty"`
}

// Name returns the MCP tool name, "update_profile".
func (t *UpdateProfileTool) Name() string { return "update_profile" }

// Description returns the text shown to the calling agent that explains what
// the tool does and how to use it.
func (t *UpdateProfileTool) Description() string {
	return `Replace the user's profile: their defaults across every project (preferred language, tone, tools, conventions), shown at the end of load_project_context. Use it only when the user states a preference as general, not about the current project — project-specific facts belong in the project memory. "content" replaces the whole profile (Markdown, at most 8 KB): read the current one from load_project_context first and pass it back with the change. "clear": true deletes it. The profile lives in the default vault, not the project's; never store secrets or personal data in it.`
}

// InputSchema returns the JSON Schema of the tool's arguments: an object
// with the optional properties content, clear and path, of which exactly
// one of content and clear must be given.
func (t *UpdateProfileTool) InputSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"content": map[string]any{"type": "string", "description": "The whole new profile, in Markdown, at most 8 KB. Replaces the current one."},
			"clear":   map[string]any{"type": "boolean", "description": "Delete the profile instead. Not with content."},
			"path":    map[string]any{"type": "string", "description": PathDescription},
		},
	}
}

// Validate decodes raw into updateProfileArgs. It returns the arguments,
// or an error when neither or both of content and clear are given, or
// content is blank or larger than maxProfileSize.
func (t *UpdateProfileTool) Validate(raw json.RawMessage) (any, error) {
	var args updateProfileArgs
	if err := decodeArgs(raw, &args); err != nil {
		return nil, err
	}
	switch {
	case args.Clear && args.Content != "":
		return nil, errors.New(`give either "content" or "clear", not both`)
	case args.Clear:
		return args, nil
	case strings.TrimSpace(args.Content) == "":
		return nil, errors.New(`"content" is required and must not be blank (or pass "clear": true to delete the profile)`)
	case len(args.Content) > maxProfileSize:
		return nil, fmt.Errorf(`"content" is %d bytes; the profile takes at most %d`, len(args.Content), maxProfileSize)
	}
	return args, nil
}

// Execute replaces the profile with the trimmed content, creating the
// vault when needed, or with Clear deletes it, leaving a missing vault
// uncreated. The vault is the one DBPathOrDefault picks for path: never a
// workspace's .sync82.json nor the last used project. Store failures are
// returned as errors.
func (t *UpdateProfileTool) Execute(ctx context.Context, rawArgs any) (ToolResult, error) {
	args := rawArgs.(updateProfileArgs)
	dbPath := t.Resolver.DBPathOrDefault(args.Path)
	if args.Clear {
		s, err := t.Stores.GetExisting(ctx, dbPath)
		if errors.Is(err, store.ErrVaultNotFound) {
			return ToolResult{Text: "There is no profile to clear."}, nil
		}
		if err != nil {
			return ToolResult{}, err
		}
		cleared, err := s.ClearProfile(ctx)
		if err != nil {
			return ToolResult{}, err
		}
		if !cleared {
			return ToolResult{Text: "There is no profile to clear."}, nil
		}
		return ToolResult{Text: "Profile cleared."}, nil
	}

	s, err := t.Stores.Get(ctx, dbPath)
	if err != nil {
		return ToolResult{}, err
	}
	content := strings.TrimSpace(args.Content)
	if err := s.WriteProfile(ctx, content); err != nil {
		return ToolResult{}, err
	}
	return ToolResult{Text: fmt.Sprintf("Profile saved (%d bytes, vault %s).", len(content), dbPath)}, nil
}
