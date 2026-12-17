package main

// Core of ARA 1348 Theatre Explorer (Explorador de Teatro): builds the
// collaboration graph from cast credits, ranks hubs, surfaces curiosities
// and finds the shortest connection path between two people.

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

type Credit struct {
	Person     string `json:"person"`
	Production string `json:"production"`
	Role       string `json:"role"`
	Year       int    `json:"year"`
}

type exploreRequest struct {
	Credits []Credit `json:"credits"`
	From    string   `json:"from"`
	To      string   `json:"to"`
}

type PersonItem struct {
	ID              string  `json:"id"`
	Title           string  `json:"title"`
	Score           float64 `json:"score"`
	Label           string  `json:"label"`
	Detail          string  `json:"detail"`
	Collaborators   int     `json:"collaborators"`
	Productions     int     `json:"productions"`
	FirstYear       int     `json:"firstYear"`
	LastYear        int     `json:"lastYear"`
	SpanYears       int     `json:"spanYears"`
	TopCollaborator string  `json:"topCollaborator,omitempty"`
	SharedWithTop   int     `json:"sharedWithTop,omitempty"`
}

type Partnership struct {
	A      string `json:"a"`
	B      string `json:"b"`
	Shared int    `json:"shared"`
}

type Summary struct {
	Count             int      `json:"count"`
	Productions       int      `json:"productions"`
	Connections       int      `json:"connections"`
	Isolated          int      `json:"isolated"`
	MeanScore         float64  `json:"meanScore"`
	TopID             string   `json:"topId"`
	TopTitle          string   `json:"topTitle"`
	MostProductions   string   `json:"mostProductions"`
	LongestSpan       string   `json:"longestSpan"`
	LongestSpanYears  int      `json:"longestSpanYears"`
	StrongestPair     string   `json:"strongestPair"`
	StrongestShared   int      `json:"strongestShared"`
	Path              []string `json:"path"`
	PathFound         bool     `json:"pathFound"`
	PathRequestedFrom string   `json:"pathFrom,omitempty"`
	PathRequestedTo   string   `json:"pathTo,omitempty"`
}

type Result struct {
	Agente        string        `json:"agente"`
	ReferenceDate string        `json:"referenceDate"`
	Items         []PersonItem  `json:"items"`
	Partnerships  []Partnership `json:"partnerships"`
	Summary       Summary       `json:"summary"`
}

func round2(n float64) float64 { return math.Round(n*100) / 100 }

// hubScore: distinct collaborators (12 pts each) + productions (8 each), cap 100.
func hubScore(collaborators, productions int) float64 {
	s := float64(collaborators*12 + productions*8)
	if s > 100 {
		s = 100
	}
	return round2(s)
}

type graph struct {
	people      map[string]bool
	productions map[string]map[string]bool // production -> people
	years       map[string][]int
	prodCount   map[string]map[string]bool // person -> productions
	edges       map[string]map[string]int   // person -> collaborator -> shared productions
}

func buildGraph(credits []Credit) (*graph, error) {
	if len(credits) == 0 {
		return nil, fmt.Errorf("credits must be a non-empty array")
	}
	g := &graph{
		people:      map[string]bool{},
		productions: map[string]map[string]bool{},
		years:       map[string][]int{},
		prodCount:   map[string]map[string]bool{},
		edges:       map[string]map[string]int{},
	}
	seen := map[string]bool{}
	for i, c := range credits {
		c.Person = strings.TrimSpace(c.Person)
		c.Production = strings.TrimSpace(c.Production)
		c.Role = strings.TrimSpace(c.Role)
		if c.Person == "" || c.Production == "" || c.Role == "" {
			return nil, fmt.Errorf("credits[%d]: person, production and role are required", i)
		}
		if c.Year < 1500 || c.Year > 2026 {
			return nil, fmt.Errorf("credits[%d]: year must be 1500..2026", i)
		}
		key := c.Person + "\x00" + c.Production + "\x00" + c.Role
		if seen[key] {
			return nil, fmt.Errorf("duplicate credit: %s in %s as %s", c.Person, c.Production, c.Role)
		}
		seen[key] = true
		g.people[c.Person] = true
		if g.productions[c.Production] == nil {
			g.productions[c.Production] = map[string]bool{}
		}
		g.productions[c.Production][c.Person] = true
		if g.prodCount[c.Person] == nil {
			g.prodCount[c.Person] = map[string]bool{}
		}
		g.prodCount[c.Person][c.Production] = true
		g.years[c.Person] = append(g.years[c.Person], c.Year)
	}
	for _, cast := range g.productions {
		names := make([]string, 0, len(cast))
		for n := range cast {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, a := range names {
			if g.edges[a] == nil {
				g.edges[a] = map[string]int{}
			}
			for _, b := range names {
				if a != b {
					g.edges[a][b]++
				}
			}
		}
	}
	return g, nil
}

// ShortestPath returns the BFS connection chain from->to (inclusive),
// or nil when there is no path or a name is unknown.
func (g *graph) ShortestPath(from, to string) []string {
	if !g.people[from] || !g.people[to] {
		return nil
	}
	if from == to {
		return []string{from}
	}
	prev := map[string]string{from: ""}
	queue := []string{from}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		neighbors := make([]string, 0, len(g.edges[cur]))
		for n := range g.edges[cur] {
			neighbors = append(neighbors, n)
		}
		sort.Strings(neighbors)
		for _, n := range neighbors {
			if _, ok := prev[n]; ok {
				continue
			}
			prev[n] = cur
			if n == to {
				path := []string{to}
				for path[0] != from {
					path = append([]string{prev[path[0]]}, path...)
				}
				return path
			}
			queue = append(queue, n)
		}
	}
	return nil
}

func Explore(credits []Credit, from, to string) (Result, error) {
	g, err := buildGraph(credits)
	if err != nil {
		return Result{}, err
	}
	names := make([]string, 0, len(g.people))
	for n := range g.people {
		names = append(names, n)
	}
	sort.Strings(names)

	items := make([]PersonItem, 0, len(names))
	connections := 0
	for _, name := range names {
		collabs := len(g.edges[name])
		connections += collabs
		prods := len(g.prodCount[name])
		years := g.years[name]
		first, last := years[0], years[0]
		for _, y := range years {
			if y < first {
				first = y
			}
			if y > last {
				last = y
			}
		}
		top, shared := "", 0
		for other, n := range g.edges[name] {
			if n > shared || (n == shared && (top == "" || other < top)) {
				top, shared = other, n
			}
		}
		label := "linked"
		if collabs == 0 {
			label = "isolated"
		}
		detail := fmt.Sprintf("%d collaborator(s) · %d production(s) · %d–%d", collabs, prods, first, last)
		if top != "" {
			detail += fmt.Sprintf(" · closest: %s (%d shared)", top, shared)
		}
		items = append(items, PersonItem{
			ID: name, Title: name, Score: hubScore(collabs, prods), Label: label,
			Detail: detail, Collaborators: collabs, Productions: prods,
			FirstYear: first, LastYear: last, SpanYears: last - first,
			TopCollaborator: top, SharedWithTop: shared,
		})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Score != items[j].Score {
			return items[i].Score > items[j].Score
		}
		return items[i].Title < items[j].Title
	})
	// Top hub(s) get the hub label.
	if len(items) > 0 && items[0].Collaborators > 0 {
		for i := range items {
			if items[i].Score == items[0].Score {
				items[i].Label = "hub"
			}
		}
	}

	pairSet := map[string]Partnership{}
	for a, others := range g.edges {
		for b, shared := range others {
			x, y := a, b
			if x > y {
				x, y = y, x
			}
			pairSet[x+"\x00"+y] = Partnership{A: x, B: y, Shared: shared}
		}
	}
	partnerships := make([]Partnership, 0, len(pairSet))
	for _, p := range pairSet {
		partnerships = append(partnerships, p)
	}
	sort.Slice(partnerships, func(i, j int) bool {
		if partnerships[i].Shared != partnerships[j].Shared {
			return partnerships[i].Shared > partnerships[j].Shared
		}
		if partnerships[i].A != partnerships[j].A {
			return partnerships[i].A < partnerships[j].A
		}
		return partnerships[i].B < partnerships[j].B
	})
	if len(partnerships) > 5 {
		partnerships = partnerships[:5]
	}

	mean := 0.0
	isolated := 0
	mostProds, longest := items[0], items[0]
	for _, it := range items {
		mean += it.Score
		if it.Collaborators == 0 {
			isolated++
		}
		if it.Productions > mostProds.Productions {
			mostProds = it
		}
		if it.SpanYears > longest.SpanYears {
			longest = it
		}
	}
	summary := Summary{
		Count:            len(items),
		Productions:      len(g.productions),
		Connections:      connections / 2,
		Isolated:         isolated,
		MeanScore:        round2(mean / float64(len(items))),
		TopID:            items[0].ID,
		TopTitle:         items[0].Title,
		MostProductions:  mostProds.Title,
		LongestSpan:      longest.Title,
		LongestSpanYears: longest.SpanYears,
		Path:             []string{},
	}
	if len(partnerships) > 0 {
		summary.StrongestPair = partnerships[0].A + " + " + partnerships[0].B
		summary.StrongestShared = partnerships[0].Shared
	}
	if from != "" && to != "" {
		summary.PathRequestedFrom = from
		summary.PathRequestedTo = to
		if path := g.ShortestPath(from, to); path != nil {
			summary.Path = path
			summary.PathFound = true
		}
	}
	return Result{
		Agente: "ara1348", ReferenceDate: "2026-12-17",
		Items: items, Partnerships: partnerships, Summary: summary,
	}, nil
}

func DemoCredits() []Credit {
	return []Credit{
		{Person: "Ana Ribeiro", Production: "The Glass Menagerie", Role: "Laura", Year: 2015},
		{Person: "Bruno Sales", Production: "The Glass Menagerie", Role: "Tom", Year: 2015},
		{Person: "Dora Lima", Production: "The Glass Menagerie", Role: "Amanda", Year: 2015},
		{Person: "Bruno Sales", Production: "A Streetcar Named Desire", Role: "Stanley", Year: 2018},
		{Person: "Caio Mendes", Production: "A Streetcar Named Desire", Role: "Mitch", Year: 2018},
		{Person: "Ana Ribeiro", Production: "Antigone", Role: "Antigone", Year: 2021},
		{Person: "Dora Lima", Production: "Antigone", Role: "Ismene", Year: 2021},
		{Person: "Elisa Prado", Production: "Antigone", Role: "Chorus", Year: 2021},
		{Person: "Caio Mendes", Production: "Waiting for Godot", Role: "Vladimir", Year: 2023},
		{Person: "Elisa Prado", Production: "Waiting for Godot", Role: "Estragon", Year: 2023},
		{Person: "Fabio Reis", Production: "Solo Monologue", Role: "Narrator", Year: 2024},
		{Person: "Ana Ribeiro", Production: "A Streetcar Named Desire", Role: "Blanche", Year: 2018},
	}
}

func Demo() Result {
	r, err := Explore(DemoCredits(), "Fabio Reis", "Caio Mendes")
	if err != nil {
		panic(err)
	}
	return r
}

func Report(r Result, lang string) string {
	titles := map[string]string{
		"en": "ARA 1348 Theatre Explorer — demo (fictional credits) (2026-12-17)",
		"pt": "ARA 1348 Explorador de Teatro — demo (créditos fictícios) (2026-12-17)",
		"es": "ARA 1348 Explorador de Teatro — demo (créditos ficticios) (2026-12-17)",
	}
	title, ok := titles[lang]
	if !ok {
		title = titles["en"]
	}
	s := r.Summary
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", title)
	fmt.Fprintf(&b, "People: %d · Productions: %d · Connections: %d · Isolated: %d · Mean hub score: %.2f\n",
		s.Count, s.Productions, s.Connections, s.Isolated, s.MeanScore)
	fmt.Fprintf(&b, "Biggest hub: %s · Most productions: %s · Longest span: %s (%d years)\n",
		s.TopTitle, s.MostProductions, s.LongestSpan, s.LongestSpanYears)
	if s.StrongestPair != "" {
		fmt.Fprintf(&b, "Strongest partnership: %s (%d shared production(s))\n", s.StrongestPair, s.StrongestShared)
	}
	if s.PathRequestedFrom != "" {
		if s.PathFound {
			fmt.Fprintf(&b, "Path %s -> %s: %s\n", s.PathRequestedFrom, s.PathRequestedTo, strings.Join(s.Path, " -> "))
		} else {
			fmt.Fprintf(&b, "Path %s -> %s: no path in these credits\n", s.PathRequestedFrom, s.PathRequestedTo)
		}
	}
	b.WriteString("\n")
	for _, it := range r.Items {
		fmt.Fprintf(&b, "  %-16s score %6.2f  %-9s %s\n", it.Title, it.Score, it.Label, it.Detail)
	}
	return b.String()
}
