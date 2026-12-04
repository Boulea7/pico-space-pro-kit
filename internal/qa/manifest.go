// Package qa implements QA evidence workflows: a declarative, idempotent static
// HTML gallery builder driven by a YAML/JSON manifest. Media is copied into the
// output directory and optionally thumbnailed with the host `sips` tool; no new
// Go dependencies are introduced.
package qa

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

// Source categories for evidence media. The four canonical classes are the
// Chinese workflow labels 真机 / 桌面 / 渲染 / 合成.
const (
	CategoryRealDevice = "real-device" // 真机: captured on the physical headset
	CategoryDesktop    = "desktop"     // 桌面: captured on a desktop browser/host
	CategoryRender     = "render"      // 渲染: engine/render output
	CategoryComposite  = "composite"   // 合成: edited/composited evidence
)

// GallerySchemaVersion is the index.json contract version.
const GallerySchemaVersion = "qa-gallery/1.0"

// CategoryLabels maps canonical category codes to bilingual display labels.
var CategoryLabels = map[string]string{
	CategoryRealDevice: "Real device / 真机",
	CategoryDesktop:    "Desktop / 桌面",
	CategoryRender:     "Render / 渲染",
	CategoryComposite:  "Composite / 合成",
}

// categoryAliases accepts English codes, common synonyms, and Chinese labels.
var categoryAliases = map[string]string{
	CategoryRealDevice: CategoryRealDevice,
	"real":             CategoryRealDevice,
	"real_device":      CategoryRealDevice,
	"realdevice":       CategoryRealDevice,
	"device":           CategoryRealDevice,
	"hardware":         CategoryRealDevice,
	"on-device":        CategoryRealDevice,
	"真机":               CategoryRealDevice,
	"真机实拍":             CategoryRealDevice,
	"实机":               CategoryRealDevice,
	"设备实拍":             CategoryRealDevice,

	CategoryDesktop: CategoryDesktop,
	"desktop-app":   CategoryDesktop,
	"host":          CategoryDesktop,
	"browser":       CategoryDesktop,
	"桌面":            CategoryDesktop,
	"桌面端":           CategoryDesktop,
	"桌面截图":          CategoryDesktop,
	"pc":            CategoryDesktop,

	CategoryRender:  CategoryRender,
	"rendered":      CategoryRender,
	"rendering":     CategoryRender,
	"render-output": CategoryRender,
	"渲染":            CategoryRender,
	"渲染图":           CategoryRender,
	"渲染产物":          CategoryRender,
	"引擎渲染":          CategoryRender,

	CategoryComposite: CategoryComposite,
	"composited":      CategoryComposite,
	"composition":     CategoryComposite,
	"edited":          CategoryComposite,
	"合成":              CategoryComposite,
	"合成图":             CategoryComposite,
	"剪辑合成":            CategoryComposite,
	"后期合成":            CategoryComposite,
}

// NormalizeCategory maps a manifest category value to one of the four canonical
// codes. It returns false for empty or unknown labels.
func NormalizeCategory(raw string) (string, bool) {
	key := strings.ToLower(strings.TrimSpace(raw))
	if key == "" {
		return "", false
	}
	key = strings.ReplaceAll(key, "_", "-")
	key = strings.ReplaceAll(key, " ", "-")
	if c, ok := categoryAliases[key]; ok {
		return c, true
	}
	// Also try the original trimmed form for labels without spaces.
	if c, ok := categoryAliases[strings.TrimSpace(raw)]; ok {
		return c, true
	}
	return "", false
}

// Manifest is the declarative gallery input (gallery.yaml or gallery.json).
type Manifest struct {
	Title    string        `json:"title" yaml:"title"`
	Subtitle string        `json:"subtitle,omitempty" yaml:"subtitle,omitempty"`
	Date     string        `json:"date,omitempty" yaml:"date,omitempty"`
	Apps     []AppManifest `json:"apps" yaml:"apps"`
}

// AppManifest groups media for one application or evidence subject.
type AppManifest struct {
	ID             string          `json:"id" yaml:"id"`
	Name           string          `json:"name" yaml:"name"`
	Category       string          `json:"category" yaml:"category"`
	SourceCategory string          `json:"source_category,omitempty" yaml:"source_category,omitempty"`
	Description    string          `json:"description,omitempty" yaml:"description,omitempty"`
	Media          []MediaManifest `json:"media" yaml:"media"`
}

// MediaManifest describes one evidence file (image or video).
type MediaManifest struct {
	File     string `json:"file" yaml:"file"`
	Title    string `json:"title,omitempty" yaml:"title,omitempty"`
	Caption  string `json:"caption,omitempty" yaml:"caption,omitempty"`
	Category string `json:"category,omitempty" yaml:"category,omitempty"`
	Kind     string `json:"kind,omitempty" yaml:"kind,omitempty"`
}

// LoadManifest reads and parses a YAML or JSON manifest. Format is chosen by
// extension with content sniffing as a fallback.
func LoadManifest(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}
	return ParseManifest(data, path)
}

// ParseManifest parses manifest bytes, choosing YAML/JSON by file extension
// and then by leading content.
func ParseManifest(data []byte, path string) (*Manifest, error) {
	var node any
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".yaml", ".yml":
		n, err := parseYAML(data)
		if err != nil {
			return nil, fmt.Errorf("invalid YAML manifest: %w", err)
		}
		node = n
	case ".json":
		if err := json.Unmarshal(data, &node); err != nil {
			return nil, fmt.Errorf("invalid JSON manifest: %w", err)
		}
	default:
		trimmed := bytes.TrimLeft(data, " \t\r\n")
		if len(trimmed) > 0 && trimmed[0] == '{' {
			if err := json.Unmarshal(data, &node); err != nil {
				return nil, fmt.Errorf("invalid JSON manifest: %w", err)
			}
		} else {
			n, err := parseYAML(data)
			if err != nil {
				return nil, fmt.Errorf("invalid YAML manifest: %w", err)
			}
			node = n
		}
	}

	// Round-trip through JSON so the tiny YAML subset and JSON share one
	// typed decoding path with the Manifest json tags.
	raw, err := json.Marshal(node)
	if err != nil {
		return nil, fmt.Errorf("normalize manifest: %w", err)
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("manifest does not match gallery schema: %w", err)
	}
	return &m, nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// slugifyAsset turns an app id/name or file base name into a stable,
// filesystem/URL-safe slug. Unicode letters and digits (including CJK) are kept;
// runs of separators/punctuation collapse to a single hyphen.
func slugifyAsset(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			prevDash = false
		case r == '-' || r == '_' || unicode.IsSpace(r):
			if !prevDash && b.Len() > 0 {
				b.WriteByte('-')
				prevDash = true
			}
		default:
			if !prevDash && b.Len() > 0 {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}
