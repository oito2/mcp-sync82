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
	"fmt"
)

// ProfileProject is the reserved top-level project holding the profile:
// the user's defaults across projects. Its name starts with "_", which
// no user-facing path accepts as a project name, so only the profile
// methods below reach it; ListTopLevelProjects and ProjectTree leave it
// out.
const ProfileProject = "_profile"

// ProfileKind is the overwrite-style document of ProfileProject that holds
// the profile's text.
const ProfileKind = "profile"

// ReadProfile returns the profile's text. ok is false, with no error,
// when there is no profile. It returns a database error on failure.
func (s *Store) ReadProfile(ctx context.Context) (content string, ok bool, err error) {
	p, err := s.FindProjectByName(ctx, ProfileProject, nil)
	if err != nil || p == nil {
		return "", false, err
	}
	content, ok, err = readDocumentIn(ctx, s.db, p.ID, ProfileKind)
	if err != nil {
		return "", false, fmt.Errorf("read profile: %w", err)
	}
	return content, ok, nil
}

// WriteProfile replaces the profile's text with content, creating the
// profile when there is none, and records ctx's author (see WithAuthor) as
// its last writer. It returns a database error on failure.
func (s *Store) WriteProfile(ctx context.Context, content string) error {
	if _, _, err := s.EnsureProject(ctx, ProfileProject, ""); err != nil {
		return fmt.Errorf("write profile: %w", err)
	}
	if err := s.WriteDocument(ctx, ProfileProject, "", ProfileKind, content); err != nil {
		return fmt.Errorf("write profile: %w", err)
	}
	return nil
}

// ClearProfile deletes the profile and reports whether there was one. It
// returns a database error on failure.
func (s *Store) ClearProfile(ctx context.Context) (bool, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM projects WHERE parent_id IS NULL AND name = ?`, ProfileProject)
	if err != nil {
		return false, fmt.Errorf("clear profile: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("clear profile: %w", err)
	}
	return n > 0, nil
}
