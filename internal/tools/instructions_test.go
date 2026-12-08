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
	"testing"
)

// maxServerInstructions bounds ServerInstructions, which clients add to
// the model's context in every session.
const maxServerInstructions = 1200

// TestServerInstructions_LengthAndToolNames verifies that ServerInstructions
// stays within maxServerInstructions characters and that every tool name it
// mentions is a registered tool.
func TestServerInstructions_LengthAndToolNames(t *testing.T) {
	if n := len([]rune(ServerInstructions)); n > maxServerInstructions {
		t.Errorf("ServerInstructions has %d characters, want at most %d", n, maxServerInstructions)
	}
	registered := map[string]bool{}
	for _, tool := range Registered(nil, nil) {
		registered[tool.Name()] = true
	}
	mentioned := 0
	for _, word := range regexp.MustCompile(`\b[a-z]+(?:_[a-z]+)+\b`).FindAllString(ServerInstructions, -1) {
		if word == "workspace_root" || word == "next_steps" {
			continue
		}
		mentioned++
		if !registered[word] {
			t.Errorf("ServerInstructions mentions %q, which is not a registered tool", word)
		}
	}
	if mentioned == 0 {
		t.Error("ServerInstructions mentions no tool")
	}
	if strings.TrimSpace(ServerInstructions) != ServerInstructions {
		t.Error("ServerInstructions has leading or trailing white space")
	}
}
