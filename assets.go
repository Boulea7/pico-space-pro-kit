// Package spaceprokit embeds repository-owned content that spacepro ships with
// its binary: the Markdown corpus searched by `spacepro docs search` and the
// built-in recipe library run by `spacepro recipe`.
//
// go:embed is chosen over reading the working tree at runtime so both features
// stay fully offline, work from any caller cwd and any install location, and
// always match the source revision the binary was built from.
package spaceprokit

import "embed"

// DocsMarkdownFS contains the repository Markdown corpus: top-level docs/*.md
// (the docs/ tree keeps its guides at the top level) and the checked-in
// skills/*/SKILL.md references. Binary assets under docs/media are excluded.
//
//go:embed docs/*.md skills/*/SKILL.md
var DocsMarkdownFS embed.FS

// RecipeFS contains the built-in declarative recipe library (recipes/*.yaml).
//
//go:embed recipes
var RecipeFS embed.FS
