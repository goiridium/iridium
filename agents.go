package iridium

import _ "embed"

// AgentsGuide is AGENTS.md, the guide for agents building apps with Iridium,
// as it stood when this version was released. The CLI writes it into new
// projects so an agent working there reads it without being told to.
//
//go:embed AGENTS.md
var AgentsGuide string
