package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCategoryIndexIsolation(t *testing.T) {
	root := t.TempDir()
	work := t.TempDir()
	workFile := filepath.Join(work, "handbuch.txt")
	if err := os.WriteFile(workFile, []byte("Vertrag Arbeit"), 0600); err != nil {
		t.Fatal(err)
	}
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("Vertrag Versicherung"))
	}))
	defer web.Close()

	cfg := Config{
		DataDir:         "cache",
		DefaultCategory: "Arbeit",
		Categories: map[string]CategorySources{
			"Arbeit":       {Sources: []string{work}},
			"Versicherung": {WebSources: []WebSource{{URL: web.URL}}},
		},
	}
	if err := atomicJSON(filepath.Join(root, "config.json"), cfg); err != nil {
		t.Fatal(err)
	}
	workIndex, workConfig, err := resolveIndex(root, "", true)
	if err != nil {
		t.Fatal(err)
	}
	insuranceIndex, insuranceConfig, err := resolveIndex(root, "VERSICHERUNG", true)
	if err != nil {
		t.Fatal(err)
	}
	if workIndex == insuranceIndex || !within(filepath.Join(root, "cache"), workIndex) || !within(filepath.Join(root, "cache"), insuranceIndex) {
		t.Fatalf("unexpected index directories: %q, %q", workIndex, insuranceIndex)
	}
	if err := syncDocs(workIndex, workConfig); err != nil {
		t.Fatal(err)
	}
	if err := syncDocs(insuranceIndex, insuranceConfig); err != nil {
		t.Fatal(err)
	}
	for index, want := range map[string]string{workIndex: workFile, insuranceIndex: web.URL} {
		m, err := readManifest(index)
		if err != nil {
			t.Fatal(err)
		}
		if len(m.Documents) != 1 || m.Documents[0].Path != want || m.Documents[0].Status != "ready" {
			t.Fatalf("index %q has unexpected documents: %+v", index, m.Documents)
		}
	}
	if err := os.Remove(workFile); err != nil {
		t.Fatal(err)
	}
	if err := syncDocs(workIndex, workConfig); err != nil {
		t.Fatal(err)
	}
	m, err := readManifest(insuranceIndex)
	if err != nil || len(m.Documents) != 1 {
		t.Fatalf("insurance index changed after work sync: %+v, %v", m, err)
	}
	text, err := os.ReadFile(filepath.Join(insuranceIndex, m.Documents[0].Texts[0]))
	if err != nil || !strings.Contains(string(text), "Vertrag Versicherung") {
		t.Fatalf("insurance text changed after work sync: %q, %v", text, err)
	}
}

func TestCategorySelectionRejectsAmbiguousScopes(t *testing.T) {
	for _, tc := range []struct {
		name     string
		config   string
		category string
		want     string
	}{
		{"missing selection", `{"categories":{"arbeit":{},"haushalt":{}}}`, "", "choose --category (available: arbeit, haushalt)"},
		{"unknown selection", `{"default_category":"arbeit","categories":{"arbeit":{}}}`, "privat", "unknown category"},
		{"unknown default", `{"default_category":"privat","categories":{"arbeit":{}}}`, "", "unknown default_category"},
		{"mixed sources", `{"sources":["legacy"],"categories":{"arbeit":{}}}`, "arbeit", "move top-level sources"},
		{"case collision", `{"categories":{"Arbeit":{},"arbeit":{}}}`, "arbeit", "duplicate category name"},
		{"path as name", `{"categories":{"../arbeit":{}}}`, "../arbeit", "invalid category name"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, "config.json"), []byte(tc.config), 0600); err != nil {
				t.Fatal(err)
			}
			_, _, err := resolveIndex(root, tc.category, false)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
}

func TestExistingIndexPath(t *testing.T) {
	root := t.TempDir()
	index := filepath.Join(root, "data")
	manifest := Manifest{Schema: 1, Documents: []Document{{ID: "existing"}}}
	if err := atomicJSON(filepath.Join(index, "manifest.json"), manifest); err != nil {
		t.Fatal(err)
	}
	for _, config := range []string{"", `{"sources":["legacy"]}`, `{"data_dir":"data","sources":["legacy"]}`} {
		if config != "" {
			if err := os.WriteFile(filepath.Join(root, "config.json"), []byte(config), 0600); err != nil {
				t.Fatal(err)
			}
		}
		dir, _, err := resolveIndex(root, "", false)
		if err != nil || dir != index {
			t.Fatalf("got %q, %v, want index %q", dir, err, index)
		}
		m, err := readManifest(dir)
		if err != nil || len(m.Documents) != 1 || m.Documents[0].ID != "existing" {
			t.Fatalf("could not read existing manifest: %+v, %v", m, err)
		}
	}
}
