package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Record is one literary-archive entry (bibliographic metadata only).
type Record struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Author   string   `json:"author"`
	Year     int      `json:"year"`
	Genre    string   `json:"genre"`
	Language string   `json:"language"`
	Pages    int      `json:"pages"`
	ISBN     string   `json:"isbn"`
	Subjects []string `json:"subjects"`
}

// Card is a catalog index card derived from a Record.
type Card struct {
	ID           string   `json:"id"`
	CallNumber   string   `json:"call_number"`
	Title        string   `json:"title"`
	Author       string   `json:"author"`
	Year         int      `json:"year"`
	Genre        string   `json:"genre"`
	Language     string   `json:"language"`
	Pages        int      `json:"pages"`
	ISBN         string   `json:"isbn"`
	Subjects     []string `json:"subjects"`
	Checksum     string   `json:"checksum"`
	Completeness int      `json:"completeness"`
	Status       string   `json:"status"` // complete|review|incomplete
	Issues       []string `json:"issues"`
	DuplicateOf  string   `json:"duplicate_of,omitempty"`
}

type Bucket struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type Summary struct {
	Agent           string   `json:"agent"`
	Date            string   `json:"date"`
	Count           int      `json:"count"`
	Unique          int      `json:"unique"`
	DuplicateCount  int      `json:"duplicate_count"`
	Complete        int      `json:"complete"`
	Review          int      `json:"review"`
	Incomplete      int      `json:"incomplete"`
	AvgCompleteness float64  `json:"avg_completeness"`
	TotalPages      int      `json:"total_pages"`
	ByGenre         []Bucket `json:"by_genre"`
	ByLanguage      []Bucket `json:"by_language"`
	ByDecade        []Bucket `json:"by_decade"`
	SubjectIndex    []Bucket `json:"subject_index"`
	Cards           []Card   `json:"cards"`
}

var foldMap = map[rune]rune{
	'à': 'a', 'á': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a', 'è': 'e', 'é': 'e', 'ê': 'e', 'ë': 'e',
	'ì': 'i', 'í': 'i', 'î': 'i', 'ï': 'i', 'ò': 'o', 'ó': 'o', 'ô': 'o', 'õ': 'o', 'ö': 'o',
	'ù': 'u', 'ú': 'u', 'û': 'u', 'ü': 'u', 'ç': 'c', 'ñ': 'n', 'ý': 'y',
}

// Normalize folds case/accents/punctuation for deduplication and sorting.
func Normalize(s string) string {
	var b strings.Builder
	lastSpace := true
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if f, ok := foldMap[r]; ok {
			r = f
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastSpace = false
		} else if !lastSpace {
			b.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}

func cleanISBN(s string) string {
	return strings.NewReplacer("-", "", " ", "").Replace(strings.TrimSpace(s))
}

// ValidISBN13 checks length, 978/979 prefix and the ISBN-13 check digit.
func ValidISBN13(s string) bool {
	d := cleanISBN(s)
	if len(d) != 13 || !(strings.HasPrefix(d, "978") || strings.HasPrefix(d, "979")) {
		return false
	}
	sum := 0
	for i, c := range d {
		if c < '0' || c > '9' {
			return false
		}
		n := int(c - '0')
		if i%2 == 1 {
			n *= 3
		}
		sum += n
	}
	return sum%10 == 0
}

// Checksum is a short SHA-256 fingerprint of the canonical metadata,
// so any later edit to a record is detectable against the archived card.
func Checksum(r Record) string {
	subj := append([]string(nil), r.Subjects...)
	sort.Strings(subj)
	canon := strings.Join([]string{
		Normalize(r.Title), Normalize(r.Author), strconv.Itoa(r.Year),
		Normalize(r.Genre), Normalize(r.Language), strconv.Itoa(r.Pages),
		cleanISBN(r.ISBN), Normalize(strings.Join(subj, ",")),
	}, "|")
	sum := sha256.Sum256([]byte(canon))
	return hex.EncodeToString(sum[:])[:12]
}

func dedupKey(r Record) string {
	if isbn := cleanISBN(r.ISBN); isbn != "" {
		return "isbn:" + isbn
	}
	return "ta:" + Normalize(r.Title) + "|" + Normalize(r.Author)
}

func callNumber(r Record) string {
	genre := strings.ToUpper(Normalize(r.Genre))
	if len(genre) > 3 {
		genre = genre[:3]
	}
	if genre == "" {
		genre = "LIT"
	}
	author := strings.ToUpper(Normalize(r.Author))
	parts := strings.Fields(author)
	surname := "ANON"
	if len(parts) > 0 {
		surname = parts[len(parts)-1]
		if len(surname) > 4 {
			surname = surname[:4]
		}
	}
	year := "s.d."
	if r.Year > 0 {
		year = strconv.Itoa(r.Year)
	}
	return genre + " " + surname + " " + year
}

// Validate returns completeness (0-100) and issue codes for one record.
func Validate(r Record) (int, []string) {
	score := 0
	issues := []string{}
	if strings.TrimSpace(r.Title) != "" {
		score += 20
	} else {
		issues = append(issues, "missing_title")
	}
	if strings.TrimSpace(r.Author) != "" {
		score += 20
	} else {
		issues = append(issues, "missing_author")
	}
	if r.Year >= 1000 && r.Year <= 2026 {
		score += 15
	} else {
		issues = append(issues, "invalid_year")
	}
	if strings.TrimSpace(r.Genre) != "" {
		score += 10
	} else {
		issues = append(issues, "missing_genre")
	}
	if strings.TrimSpace(r.Language) != "" {
		score += 10
	} else {
		issues = append(issues, "missing_language")
	}
	if r.Pages > 0 {
		score += 10
	} else {
		issues = append(issues, "missing_pages")
	}
	if strings.TrimSpace(r.ISBN) == "" {
		issues = append(issues, "missing_isbn")
	} else if ValidISBN13(r.ISBN) {
		score += 10
	} else {
		issues = append(issues, "invalid_isbn")
	}
	if len(r.Subjects) > 0 {
		score += 5
	} else {
		issues = append(issues, "missing_subjects")
	}
	return score, issues
}

func statusOf(score int) string {
	switch {
	case score >= 90:
		return "complete"
	case score >= 60:
		return "review"
	default:
		return "incomplete"
	}
}

func buckets(m map[string]int) []Bucket {
	out := []Bucket{}
	for k, v := range m {
		out = append(out, Bucket{k, v})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// Catalog validates, checksums, deduplicates and indexes records into cards.
func Catalog(records []Record) (Summary, error) {
	if len(records) == 0 {
		return Summary{}, fmt.Errorf("no records")
	}
	s := Summary{Agent: "ara1332", Date: "2026-12-17", Count: len(records)}
	seen := map[string]string{} // dedup key -> first card id
	genre, language, decade, subjects := map[string]int{}, map[string]int{}, map[string]int{}, map[string]int{}
	totalScore := 0
	for i, r := range records {
		id := strings.TrimSpace(r.ID)
		if id == "" {
			id = fmt.Sprintf("rec-%03d", i+1)
		}
		score, issues := Validate(r)
		card := Card{
			ID: id, CallNumber: callNumber(r), Title: r.Title, Author: r.Author,
			Year: r.Year, Genre: r.Genre, Language: r.Language, Pages: r.Pages,
			ISBN: r.ISBN, Subjects: r.Subjects, Checksum: Checksum(r),
			Completeness: score, Status: statusOf(score), Issues: issues,
		}
		if card.Subjects == nil {
			card.Subjects = []string{}
		}
		key := dedupKey(r)
		if first, dup := seen[key]; dup {
			card.DuplicateOf = first
			s.DuplicateCount++
		} else {
			seen[key] = id
			s.Unique++
			// Index/statistics count unique works only.
			if g := strings.TrimSpace(r.Genre); g != "" {
				genre[g]++
			}
			if l := strings.TrimSpace(r.Language); l != "" {
				language[l]++
			}
			if r.Year >= 1000 && r.Year <= 2026 {
				decade[fmt.Sprintf("%ds", r.Year/10*10)]++
			}
			for _, sub := range r.Subjects {
				if sub = strings.TrimSpace(sub); sub != "" {
					subjects[sub]++
				}
			}
			if r.Pages > 0 {
				s.TotalPages += r.Pages
			}
		}
		switch card.Status {
		case "complete":
			s.Complete++
		case "review":
			s.Review++
		default:
			s.Incomplete++
		}
		totalScore += score
		s.Cards = append(s.Cards, card)
	}
	s.AvgCompleteness = math.Round(float64(totalScore)/float64(len(records))*10) / 10
	s.ByGenre, s.ByLanguage, s.ByDecade, s.SubjectIndex = buckets(genre), buckets(language), buckets(decade), buckets(subjects)
	// Index-card order: author, then title (folded), stable for duplicates.
	sort.SliceStable(s.Cards, func(i, j int) bool {
		a, b := Normalize(s.Cards[i].Author), Normalize(s.Cards[j].Author)
		if a != b {
			return a < b
		}
		return Normalize(s.Cards[i].Title) < Normalize(s.Cards[j].Title)
	})
	return s, nil
}

// DemoRecords is the deterministic, fictional, offline demo archive.
// It deliberately contains one duplicate and one incomplete card.
func DemoRecords() []Record {
	return []Record{
		{"lit-001", "The Ink Blue Library", "Marina Vale", 1998, "novel", "en", 342, "9780306406157", []string{"libraries", "memory"}},
		{"lit-002", "Cartas do Farol", "Tomás Ribeiro", 1974, "letters", "pt", 188, "9783161484100", []string{"sea", "correspondence"}},
		{"lit-003", "Poemas de la Niebla", "Lucía Ferrer", 1962, "poetry", "es", 96, "9780201379624", []string{"fog", "lyric"}},
		{"lit-004", "The Ink Blue Library", "Marina Vale", 1998, "novel", "en", 342, "978-0-306-40615-7", []string{"libraries", "memory"}},
		{"lit-005", "A Field Guide to Lost Verses", "Ana Prado", 2011, "essay", "en", 264, "9780132350884", []string{"poetry", "archives"}},
		{"lit-006", "Crónica sin fecha", "", 0, "", "es", 0, "", nil},
		{"lit-007", "O Jardim de Papel", "Inês Duarte", 2005, "novel", "pt", 421, "9780596517748", []string{"gardens", "family"}},
		{"lit-008", "Marginalia", "Jonas Feld", 1987, "essay", "en", 203, "9781449355739", []string{"reading", "notes"}},
	}
}
