package main

import (
	"os"
	"strings"
	"testing"
)

func TestISBN13(t *testing.T) {
	if !ValidISBN13("9780306406157") || !ValidISBN13("978-0-306-40615-7") {
		t.Fatal("valid isbn rejected")
	}
	if ValidISBN13("9780306406158") || ValidISBN13("123") || ValidISBN13("978030640615X") {
		t.Fatal("invalid isbn accepted")
	}
}

func TestNormalizeAndChecksum(t *testing.T) {
	if Normalize("  Tomás   Ribeiro! ") != "tomas ribeiro" {
		t.Fatal(Normalize("  Tomás   Ribeiro! "))
	}
	a := DemoRecords()[0]
	b := a
	b.Subjects = []string{"memory", "libraries"} // order must not matter
	if Checksum(a) != Checksum(b) || len(Checksum(a)) != 12 {
		t.Fatal("checksum not stable")
	}
	b.Title = "Another Title"
	if Checksum(a) == Checksum(b) {
		t.Fatal("checksum must change when metadata changes")
	}
}

func TestValidate(t *testing.T) {
	if score, issues := Validate(DemoRecords()[0]); score != 100 || len(issues) != 0 {
		t.Fatalf("complete record: %d %v", score, issues)
	}
	score, issues := Validate(Record{Title: "X", Year: 3000, ISBN: "9780306406158"})
	if score >= 60 || len(issues) < 4 {
		t.Fatalf("sparse record: %d %v", score, issues)
	}
}

func TestCatalogDemo(t *testing.T) {
	s, err := Catalog(DemoRecords())
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 8 || s.Unique != 7 || s.DuplicateCount != 1 {
		t.Fatalf("counts: %+v", s)
	}
	if s.Complete != 7 || s.Incomplete != 1 || s.Review != 0 {
		t.Fatalf("statuses: complete=%d review=%d incomplete=%d", s.Complete, s.Review, s.Incomplete)
	}
	// duplicate detected despite hyphenated ISBN spelling
	var dup *Card
	for i := range s.Cards {
		if s.Cards[i].DuplicateOf != "" {
			dup = &s.Cards[i]
		}
	}
	if dup == nil || dup.DuplicateOf != "lit-001" {
		t.Fatalf("duplicate: %+v", dup)
	}
	// index-card order by author; anonymous incomplete card first
	if s.Cards[0].ID != "lit-006" {
		t.Fatalf("first card %s", s.Cards[0].ID)
	}
	// subject index counts unique works only: "libraries" once, not twice
	for _, b := range s.SubjectIndex {
		if b.Name == "libraries" && b.Count != 1 {
			t.Fatalf("libraries counted %d", b.Count)
		}
	}
	if len(s.ByGenre) == 0 || s.ByGenre[0].Name != "essay" || s.TotalPages <= 0 {
		t.Fatalf("buckets/pages: %+v %d", s.ByGenre, s.TotalPages)
	}
}

func TestCatalogDedupWithoutISBN(t *testing.T) {
	s, err := Catalog([]Record{
		{ID: "a", Title: "Poemas da Névoa", Author: "Ana Prado", Year: 2001},
		{ID: "b", Title: "poemas da nevoa", Author: "ANA PRADO", Year: 2001},
	})
	if err != nil || s.Unique != 1 || s.DuplicateCount != 1 {
		t.Fatalf("%+v %v", s, err)
	}
	if _, err := Catalog(nil); err == nil {
		t.Fatal("empty should fail")
	}
}

func TestChartDeterministic(t *testing.T) {
	s, _ := Catalog(DemoRecords())
	a, b := ChartSVG(s), ChartSVG(s)
	if a != b || !strings.Contains(a, "ARA 1332") || !strings.Contains(a, "(dup)") {
		t.Fatal("chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1332-lang",
		`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, `||"en"`} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	// same key set in the three dictionaries: each key appears 3 times as "key:\""
	for _, key := range []string{"title", "subtitle", "drawer", "subjects", "indicators",
		"cards", "search", "catalog", "limits", "completeS", "dup", "err"} {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md",
			"assets/demo.gif", "assets/print.png", "assets/grafico.svg", "13320"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
