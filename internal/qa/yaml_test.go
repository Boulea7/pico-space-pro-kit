package qa

import (
	"testing"
)

func TestParseYAMLManifestSubset(t *testing.T) {
	src := []byte(`# leading comment
title: Gallery Title
subtitle: "A quoted subtitle"
date: 2026-12-04

apps:
  - id: netsight-mr
    name: NetSight MR
    category: real-device
    description: LAN scanner
    media:
      - file: shots/main.png
        title: Main panel
        category: 真机
      - file: shots/other.jpg
        title: 'Second: shot'
        caption: |
          Line one
          Line two
  - id: render-app
    name: Render App
    category: render
    media:
      - file: shots/render.png
        title: Rendered
        category: composite
`)
	m, err := ParseManifest(src, "gallery.yaml")
	if err != nil {
		t.Fatalf("ParseManifest yaml: %v", err)
	}
	if m.Title != "Gallery Title" || m.Subtitle != "A quoted subtitle" || m.Date != "2026-12-04" {
		t.Fatalf("scalar fields wrong: %+v", m)
	}
	if len(m.Apps) != 2 {
		t.Fatalf("apps = %d, want 2", len(m.Apps))
	}
	a0 := m.Apps[0]
	if a0.ID != "netsight-mr" || a0.Name != "NetSight MR" || a0.Category != "real-device" {
		t.Fatalf("app0 wrong: %+v", a0)
	}
	if len(a0.Media) != 2 {
		t.Fatalf("app0 media = %d, want 2", len(a0.Media))
	}
	if a0.Media[0].File != "shots/main.png" || a0.Media[0].Category != "真机" {
		t.Fatalf("media0 wrong: %+v", a0.Media[0])
	}
	if a0.Media[1].Title != "Second: shot" {
		t.Fatalf("single-quoted title with colon wrong: %q", a0.Media[1].Title)
	}
	if a0.Media[1].Caption != "Line one\nLine two\n" {
		t.Fatalf("block scalar caption wrong: %q", a0.Media[1].Caption)
	}
	if c, ok := NormalizeCategory(a0.Media[0].Category); !ok || c != CategoryRealDevice {
		t.Fatalf("Chinese category normalize: %q ok=%v", a0.Media[0].Category, ok)
	}
	if c, ok := NormalizeCategory(m.Apps[1].Category); !ok || c != CategoryRender {
		t.Fatalf("render category normalize: %q", m.Apps[1].Category)
	}
	if c, ok := NormalizeCategory(m.Apps[1].Media[0].Category); !ok || c != CategoryComposite {
		t.Fatalf("composite category normalize: %q", m.Apps[1].Media[0].Category)
	}
}

func TestParseYAMLSameIndentSequenceAndJSON(t *testing.T) {
	src := []byte(`title: Same Indent
apps:
- id: a
  name: App A
  category: desktop
  media:
  - file: a.png
    title: A
- id: b
  name: App B
  category: 桌面
  media:
  - file: b.png
    title: B
`)
	m, err := ParseManifest(src, "gallery.yml")
	if err != nil {
		t.Fatalf("same-indent YAML: %v", err)
	}
	if len(m.Apps) != 2 || m.Apps[0].ID != "a" || len(m.Apps[0].Media) != 1 {
		t.Fatalf("same-indent parse wrong: %+v", m.Apps)
	}
	if c, ok := NormalizeCategory(m.Apps[1].Category); !ok || c != CategoryDesktop {
		t.Fatalf("Chinese 桌面 -> desktop, got %q ok=%v", m.Apps[1].Category, ok)
	}

	jsonSrc := []byte(`{"title":"JSON","apps":[{"id":"j","name":"J","category":"real-device","media":[{"file":"j.png","title":"J"}]}]}`)
	mj, err := ParseManifest(jsonSrc, "gallery.json")
	if err != nil {
		t.Fatalf("ParseManifest json: %v", err)
	}
	if mj.Title != "JSON" || len(mj.Apps) != 1 || mj.Apps[0].Media[0].File != "j.png" {
		t.Fatalf("json manifest wrong: %+v", mj)
	}
}

func TestNormalizeCategoryUnknown(t *testing.T) {
	if _, ok := NormalizeCategory(""); ok {
		t.Fatal("empty category must fail")
	}
	if _, ok := NormalizeCategory("mystery"); ok {
		t.Fatal("unknown category must fail")
	}
	for _, raw := range []string{"REAL-DEVICE", "Real Device", "real_device", "真机实拍", "PC", "渲染图", "后期合成"} {
		if _, ok := NormalizeCategory(raw); !ok {
			t.Errorf("expected alias %q to normalize", raw)
		}
	}
}

func TestSlugifyAsset(t *testing.T) {
	cases := map[string]string{
		"NetSight MR":        "netsight-mr",
		"Main Panel!":        "main-panel",
		"中文 应用":              "中文-应用",
		"shots/main.png":     "shots-main-png",
		"  --- spaced ---  ": "spaced",
	}
	for in, want := range cases {
		if got := slugifyAsset(in); got != want {
			t.Errorf("slugifyAsset(%q) = %q, want %q", in, got, want)
		}
	}
}
