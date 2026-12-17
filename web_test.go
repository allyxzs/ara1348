package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var health map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		t.Fatal(err)
	}
	if health["ok"] != true || health["agente"] != "ara1348" || health["porta"] != float64(13480) {
		t.Fatalf("health: %v", health)
	}

	resp2, err := http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	var demo Result
	if err := json.NewDecoder(resp2.Body).Decode(&demo); err != nil {
		t.Fatal(err)
	}
	if demo.Summary.Count != 6 {
		t.Fatalf("demo count: %+v", demo.Summary)
	}
}

func TestPostExploreAndErrors(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	body := `{"credits":[{"person":"Ana","production":"P1","role":"Lead","year":2015}]}`
	resp, err := http.Post(srv.URL+"/api/explore", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST explore status %d", resp.StatusCode)
	}
	resp, err = http.Post(srv.URL+"/api/explore", "application/json", strings.NewReader("{nope"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid body status %d, want 400", resp.StatusCode)
	}
	resp, err = http.Get(srv.URL + "/api/nope")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown route status %d, want 404", resp.StatusCode)
	}
}

func dictionaries(t *testing.T) map[string]map[string]string {
	t.Helper()
	marker := `<script id="i18n-data" type="application/json">`
	start := strings.Index(paginaHTML, marker)
	if start < 0 {
		t.Fatal("i18n JSON not embedded")
	}
	start += len(marker)
	end := strings.Index(paginaHTML[start:], "</script>")
	var data map[string]map[string]string
	if err := json.Unmarshal([]byte(paginaHTML[start:start+end]), &data); err != nil {
		t.Fatal(err)
	}
	return data
}

func TestI18nDictionariesSameKeys(t *testing.T) {
	d := dictionaries(t)
	keys := func(lang string) []string {
		out := make([]string, 0, len(d[lang]))
		for k, v := range d[lang] {
			if strings.TrimSpace(v) == "" {
				t.Fatalf("%s.%s empty", lang, k)
			}
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	}
	en := keys("en")
	if strings.Join(keys("pt"), ",") != strings.Join(en, ",") {
		t.Fatal("pt keys differ from en")
	}
	if strings.Join(keys("es"), ",") != strings.Join(en, ",") {
		t.Fatal("es keys differ from en")
	}
}

func TestPageSelectorDefaultLocalStorageNoCDN(t *testing.T) {
	for _, lang := range []string{"en", "pt", "es"} {
		if !strings.Contains(paginaHTML, `data-lang="`+lang+`"`) {
			t.Fatalf("selector missing %s", lang)
		}
	}
	if !strings.Contains(paginaHTML, `localStorage.getItem("ara1348-lang") || "en"`) {
		t.Fatal("EN default with saved preference missing")
	}
	if !strings.Contains(paginaHTML, `localStorage.setItem("ara1348-lang"`) {
		t.Fatal("preference save missing")
	}
	if !strings.Contains(paginaHTML, `<html lang="en">`) {
		t.Fatal("html lang=en missing")
	}
	if strings.Contains(paginaHTML, "https://") {
		t.Fatal("external resource in page")
	}
	if strings.Contains(strings.ReplaceAll(paginaHTML, "http://127.0.0.1", ""), "http://") {
		t.Fatal("external http resource in page")
	}
}

func TestReadmesLinkEachOther(t *testing.T) {
	files := []string{"README.md", "README.pt-BR.md", "README.es.md"}
	for _, name := range files {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("%s missing: %v", name, err)
		}
		text := string(raw)
		head := text
		if len(head) > 1200 {
			head = head[:1200]
		}
		for _, other := range files {
			if other != name && !strings.Contains(head, other) {
				t.Fatalf("%s must link %s at the top", name, other)
			}
		}
		if !strings.Contains(text, "assets/demo.gif") {
			t.Fatalf("%s must show demo.gif", name)
		}
		if !strings.Contains(text, "127.0.0.1:13480") {
			t.Fatalf("%s must document the local port", name)
		}
	}
}
