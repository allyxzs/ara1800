package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var health map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil || health["agente"] != "ara1800" {
		t.Fatalf("health = %s", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "alternatives") {
		t.Fatalf("demo = %d %s", rec.Code, rec.Body.String())
	}
}

func TestPageTrilingual(t *testing.T) {
	for _, frag := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "ara1800-lang", `"en":{`, `"pt":{`, `"es":{`} {
		if !strings.Contains(pageHTML, frag) {
			t.Fatalf("page missing %s", frag)
		}
	}
	seg := pageHTML[strings.Index(pageHTML, "const I18N="):]
	seg = seg[:strings.Index(seg, ";\nlet lang")]
	for _, key := range []string{"title", "subtitle", "hero", "alternatives", "best", "total", "minutes", "ride", "wait", "stops", "transfers", "fare", "direct", "via", "from", "to", "try", "tryhint", "run", "ok", "err", "limits"} {
		if strings.Count(seg, `"`+key+`":`) != 3 {
			t.Fatalf("i18n key %s not in all 3 languages", key)
		}
	}
}

func TestReadmesLinked(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg"} {
			if !strings.Contains(string(raw), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}
