package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// Wire is one wire in a harness.
type Wire struct {
	ID     string  `json:"id"`
	Gauge  int     `json:"gauge"`
	Length float64 `json:"lengthInches"`
	From   string  `json:"from"`
	To     string  `json:"to"`
}

// Harness is a wire harness design to check.
type Harness struct {
	Name  string `json:"name"`
	Wires []Wire `json:"wires"`
}

// Violation is one broken design rule.
type Violation struct {
	WireID  string `json:"wireId"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

// Result is what the API sends back.
type Result struct {
	Harness    string      `json:"harness"`
	Passed     bool        `json:"passed"`
	Violations []Violation `json:"violations"`
}

var allowedGauges = map[int]bool{12: true, 14: true, 16: true, 18: true, 20: true, 22: true, 24: true}

const maxLength = 240.0

// checkHarness runs every design rule and returns the violations.
func checkHarness(h Harness) []Violation {
	violations := []Violation{}
	seen := map[string]bool{}

	for _, w := range h.Wires {
		if seen[w.ID] {
			violations = append(violations, Violation{w.ID, "UNIQUE_ID", "wire ID is used more than once"})
		}
		seen[w.ID] = true

		if !allowedGauges[w.Gauge] {
			violations = append(violations, Violation{w.ID, "GAUGE", fmt.Sprintf("gauge %d is not an approved size", w.Gauge)})
		}
		if w.Length <= 0 || w.Length > maxLength {
			violations = append(violations, Violation{w.ID, "LENGTH", fmt.Sprintf("length %.1f in. must be between 0 and %.0f", w.Length, maxLength)})
		}
		if w.From == "" || w.To == "" {
			violations = append(violations, Violation{w.ID, "CONNECTOR", "both ends need a connector"})
		} else if w.From == w.To {
			violations = append(violations, Violation{w.ID, "SAME_CONNECTOR", "wire starts and ends at the same connector"})
		}
	}
	return violations
}

func handleCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "use POST", http.StatusMethodNotAllowed)
		return
	}

	var h Harness
	if err := json.NewDecoder(r.Body).Decode(&h); err != nil {
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	violations := checkHarness(h)
	result := Result{Harness: h.Name, Passed: len(violations) == 0, Violations: violations}

	log.Printf("checked %q: %d wires, %d violations", h.Name, len(h.Wires), len(violations))
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func main() {
	http.HandleFunc("/check", handleCheck)
	log.Println("DRC service running on http://localhost:8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
