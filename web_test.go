package main

import (
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestHealthAndRoutineAPI(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1160"`) ||
		!strings.Contains(rec.Body.String(), "11600") {
		t.Fatalf("health %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/routine",
		strings.NewReader(`{"week":24,"sleep_hours":7.5,"water_glasses":6,"walk_minutes":25,"meals":3}`)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"score":88`) {
		t.Fatalf("routine %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/routine", strings.NewReader(`{"week":99}`)))
	if rec.Code != 400 {
		t.Fatalf("invalid should be 400, got %d", rec.Code)
	}
}

func dictKeys(segment string) []string {
	re := regexp.MustCompile(`(?:^|[{,] *)"([a-z_]+)":`)
	var out []string
	for _, m := range re.FindAllStringSubmatch(segment, -1) {
		out = append(out, m[1])
	}
	return out
}

func TestTrilingualPageAndReadmes(t *testing.T) {
	if !strings.Contains(pageHTML, "localStorage") || !strings.Contains(pageHTML, "ara1160-lang") {
		t.Fatal("language selector/preference missing")
	}
	en := strings.Split(strings.Split(pageHTML, `"en": {`)[1], `}, "pt"`)[0]
	pt := strings.Split(strings.Split(pageHTML, `"pt": {`)[1], `}, "es"`)[0]
	es := strings.Split(strings.Split(pageHTML, `"es": {`)[1], `}};`)[0]
	ke, kp, ks := dictKeys(en), dictKeys(pt), dictKeys(es)
	if len(ke) < 20 || strings.Join(ke, ",") != strings.Join(kp, ",") ||
		strings.Join(ke, ",") != strings.Join(ks, ",") {
		t.Fatalf("i18n keys differ en=%v pt=%v es=%v", ke, kp, ks)
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), "README.pt-BR.md") || !strings.Contains(string(b), "README.es.md") {
			t.Fatalf("%s missing language links", f)
		}
	}
}
