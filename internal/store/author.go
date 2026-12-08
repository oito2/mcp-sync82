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
	"strings"
	"unicode"
	"unicode/utf8"
)

// maxAuthorRunes is the most characters SanitizeAuthor keeps of a name.
const maxAuthorRunes = 64

// authorKey is the context key under which WithAuthor stores the author.
type authorKey struct{}

// WithAuthor returns a copy of ctx whose writes record name, cleaned by
// SanitizeAuthor, as their author. A name that cleans to "" (or "" itself)
// makes the writes record no author, even when ctx carried one.
func WithAuthor(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, authorKey{}, SanitizeAuthor(name))
}

// Author returns the author WithAuthor stored in ctx, "" when there is
// none.
func Author(ctx context.Context) string {
	name, _ := ctx.Value(authorKey{}).(string)
	return name
}

// authorFrom returns the author WithAuthor stored in ctx, as the value to
// write in an author column: NULL when there is none.
func authorFrom(ctx context.Context) any {
	return nullableString(Author(ctx))
}

// SanitizeAuthor returns name trimmed, without control, format or other
// non-printable characters and without the characters that would end an
// entry id marker's author attribute (`"`, `<`, `>` and `\`), its runs of
// white space joined into one space, cut to maxAuthorRunes characters.
// Invalid UTF-8 is dropped.
func SanitizeAuthor(name string) string {
	var b strings.Builder
	space := false
	for _, r := range name {
		switch {
		case r == utf8.RuneError:
			continue
		case unicode.IsSpace(r):
			space = b.Len() > 0
			continue
		case !unicode.IsPrint(r) || strings.ContainsRune(`"<>\`, r):
			continue
		}
		if space {
			b.WriteByte(' ')
			space = false
		}
		b.WriteRune(r)
	}
	out := b.String()
	if utf8.RuneCountInString(out) > maxAuthorRunes {
		out = strings.TrimRight(string([]rune(out)[:maxAuthorRunes]), " ")
	}
	return out
}
