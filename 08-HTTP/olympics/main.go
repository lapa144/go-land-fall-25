//go:build !solution

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"sort"
	"strconv"
)

type Result struct {
	Athlete string `json:"athlete"`
	Age     int    `json:"age"`
	Country string `json:"country"`
	Year    int    `json:"year"`
	Date    string `json:"date"`
	Sport   string `json:"sport"`
	Gold    int    `json:"gold"`
	Silver  int    `json:"silver"`
	Bronze  int    `json:"bronze"`
	Total   int    `json:"total"`
}

type MedalSummary struct {
	Gold   int `json:"gold"`
	Silver int `json:"silver"`
	Bronze int `json:"bronze"`
	Total  int `json:"total"`
}

type AthleteResponse struct {
	Athlete      string                  `json:"athlete"`
	Country      string                  `json:"country"`
	Medals       MedalSummary            `json:"medals"`
	MedalsByYear map[string]MedalSummary `json:"medals_by_year"`
}

type CountryResponse struct {
	Country string `json:"country"`
	Gold    int    `json:"gold"`
	Silver  int    `json:"silver"`
	Bronze  int    `json:"bronze"`
	Total   int    `json:"total"`
}

type Server struct {
	results        []Result
	athleteCountry map[string]string
}

func main() {
	port := flag.String("port", "", "port to listen")
	dataPath := flag.String("data", "", "path to data json")
	flag.Parse()

	if *port == "" || *dataPath == "" {
		log.Fatal("both -port and -data must be set")
	}

	f, err := os.Open(*dataPath)
	if err != nil {
		log.Fatal(err)
	}

	defer func() {
		_ = f.Close()
	}()

	var results []Result
	if err := json.NewDecoder(f).Decode(&results); err != nil {
		log.Fatal(err)
	}

	s := &Server{
		results:        results,
		athleteCountry: make(map[string]string),
	}

	for _, r := range results {
		if _, ok := s.athleteCountry[r.Athlete]; !ok {
			s.athleteCountry[r.Athlete] = r.Country
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/athlete-info", s.handleAthleteInfo)
	mux.HandleFunc("/top-athletes-in-sport", s.handleTopAthletesInSport)
	mux.HandleFunc("/top-countries-in-year", s.handleTopCountriesInYear)

	addr := ":" + *port
	log.Printf("listening on %s", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func (s *Server) handleAthleteInfo(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		http.Error(w, "missing name", http.StatusBadRequest)
		return
	}

	total := MedalSummary{}
	byYear := make(map[int]*MedalSummary)
	found := false

	for _, rec := range s.results {
		if rec.Athlete != name {
			continue
		}

		found = true

		total.Gold += rec.Gold
		total.Silver += rec.Silver
		total.Bronze += rec.Bronze

		ys, ok := byYear[rec.Year]
		if !ok {
			ys = &MedalSummary{}
			byYear[rec.Year] = ys
		}

		ys.Gold += rec.Gold
		ys.Silver += rec.Silver
		ys.Bronze += rec.Bronze
	}

	if !found {
		http.Error(w, fmt.Sprintf("athlete %s not found", name), http.StatusNotFound)
		return
	}

	total.Total = total.Gold + total.Silver + total.Bronze

	respByYear := make(map[string]MedalSummary, len(byYear))
	for y, ms := range byYear {
		ms.Total = ms.Gold + ms.Silver + ms.Bronze
		respByYear[strconv.Itoa(y)] = *ms
	}

	country := s.athleteCountry[name]

	resp := AthleteResponse{
		Athlete:      name,
		Country:      country,
		Medals:       total,
		MedalsByYear: respByYear,
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

type athleteAgg struct {
	name    string
	country string
	medals  MedalSummary
	byYear  map[int]*MedalSummary
}

func (s *Server) handleTopAthletesInSport(w http.ResponseWriter, r *http.Request) {
	sport := r.URL.Query().Get("sport")
	if sport == "" {
		http.Error(w, "missing sport", http.StatusBadRequest)
		return
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 3

	if limitStr != "" {
		l, err := strconv.Atoi(limitStr)
		if err != nil || l <= 0 {
			http.Error(w, "invalid limit", http.StatusBadRequest)
			return
		}

		limit = l
	}

	athletes := make(map[string]*athleteAgg)

	for _, rec := range s.results {
		if rec.Sport != sport {
			continue
		}

		agg, ok := athletes[rec.Athlete]
		if !ok {
			agg = &athleteAgg{
				name:    rec.Athlete,
				country: s.athleteCountry[rec.Athlete],
				medals:  MedalSummary{},
				byYear:  make(map[int]*MedalSummary),
			}
			athletes[rec.Athlete] = agg
		}

		agg.medals.Gold += rec.Gold
		agg.medals.Silver += rec.Silver
		agg.medals.Bronze += rec.Bronze

		ys, ok := agg.byYear[rec.Year]
		if !ok {
			ys = &MedalSummary{}
			agg.byYear[rec.Year] = ys
		}

		ys.Gold += rec.Gold
		ys.Silver += rec.Silver
		ys.Bronze += rec.Bronze
	}

	if len(athletes) == 0 {
		http.Error(w, fmt.Sprintf("sport '%s' not found", sport), http.StatusNotFound)
		return
	}

	list := make([]*athleteAgg, 0, len(athletes))
	for _, agg := range athletes {
		agg.medals.Total = agg.medals.Gold + agg.medals.Silver + agg.medals.Bronze
		for _, ms := range agg.byYear {
			ms.Total = ms.Gold + ms.Silver + ms.Bronze
		}

		list = append(list, agg)
	}

	sort.Slice(list, func(i, j int) bool {
		a := list[i]
		b := list[j]

		if a.medals.Gold != b.medals.Gold {
			return a.medals.Gold > b.medals.Gold
		}

		if a.medals.Silver != b.medals.Silver {
			return a.medals.Silver > b.medals.Silver
		}

		if a.medals.Bronze != b.medals.Bronze {
			return a.medals.Bronze > b.medals.Bronze
		}

		return a.name < b.name
	})

	if limit > len(list) {
		limit = len(list)
	}

	resp := make([]AthleteResponse, 0, limit)
	for i := 0; i < limit; i++ {
		agg := list[i]

		byYearStr := make(map[string]MedalSummary, len(agg.byYear))
		for y, ms := range agg.byYear {
			byYearStr[strconv.Itoa(y)] = *ms
		}

		resp = append(resp, AthleteResponse{
			Athlete:      agg.name,
			Country:      agg.country,
			Medals:       agg.medals,
			MedalsByYear: byYearStr,
		})
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleTopCountriesInYear(w http.ResponseWriter, r *http.Request) {
	yearStr := r.URL.Query().Get("year")
	if yearStr == "" {
		http.Error(w, "missing year", http.StatusBadRequest)
		return
	}

	year, err := strconv.Atoi(yearStr)
	if err != nil {
		http.Error(w, "invalid year", http.StatusBadRequest)
		return
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 3

	if limitStr != "" {
		l, err := strconv.Atoi(limitStr)
		if err != nil || l <= 0 {
			http.Error(w, "invalid limit", http.StatusBadRequest)
			return
		}

		limit = l
	}

	countries := make(map[string]*MedalSummary)

	for _, rec := range s.results {
		if rec.Year != year {
			continue
		}

		ms, ok := countries[rec.Country]
		if !ok {
			ms = &MedalSummary{}
			countries[rec.Country] = ms
		}

		ms.Gold += rec.Gold
		ms.Silver += rec.Silver
		ms.Bronze += rec.Bronze
	}

	if len(countries) == 0 {
		http.Error(w, fmt.Sprintf("year %d not found", year), http.StatusNotFound)
		return
	}

	type countryAgg struct {
		name   string
		medals MedalSummary
	}

	list := make([]countryAgg, 0, len(countries))
	for name, ms := range countries {
		ms.Total = ms.Gold + ms.Silver + ms.Bronze
		list = append(list, countryAgg{
			name:   name,
			medals: *ms,
		})
	}

	sort.Slice(list, func(i, j int) bool {
		a := list[i]
		b := list[j]

		if a.medals.Gold != b.medals.Gold {
			return a.medals.Gold > b.medals.Gold
		}

		if a.medals.Silver != b.medals.Silver {
			return a.medals.Silver > b.medals.Silver
		}

		if a.medals.Bronze != b.medals.Bronze {
			return a.medals.Bronze > b.medals.Bronze
		}

		return a.name < b.name
	})

	if limit > len(list) {
		limit = len(list)
	}

	resp := make([]CountryResponse, 0, limit)

	for i := 0; i < limit; i++ {
		agg := list[i]
		resp = append(resp, CountryResponse{
			Country: agg.name,
			Gold:    agg.medals.Gold,
			Silver:  agg.medals.Silver,
			Bronze:  agg.medals.Bronze,
			Total:   agg.medals.Total,
		})
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
