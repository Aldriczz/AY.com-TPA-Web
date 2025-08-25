package utils

import (
	"math"
	"strings"
	"unicode"
)

func DamerauLevenshtein(a, b string) int {
	a = strings.ToLower(a)
	b = strings.ToLower(b)
	
	lenA := len(a)
	lenB := len(b)
	
	if lenA == 0 {
		return lenB
	}
	if lenB == 0 {
		return lenA
	}
	dist := make([][]int, lenA+1)
	for i := range dist {
		dist[i] = make([]int, lenB+1)
	}
	
	for i := 0; i <= lenA; i++ {
		dist[i][0] = i
	}
	for j := 0; j <= lenB; j++ {
		dist[0][j] = j
	}
	
	for i := 1; i <= lenA; i++ {
		for j := 1; j <= lenB; j++ {
			cost := 0
			if a[i-1] != b[j-1] {
				cost = 1
			}
			
			dist[i][j] = min(
				dist[i-1][j]+1,  
				dist[i][j-1]+1,    
				dist[i-1][j-1]+cost,
			)
			
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				dist[i][j] = min(
					dist[i][j],
					dist[i-2][j-2]+cost,
				)
			}
		}
	}
	
	return dist[lenA][lenB]
}

func NormalizedDamerauLevenshtein(a, b string) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 1.0
	}
	
	distance := float64(DamerauLevenshtein(a, b))
	maxLen := math.Max(float64(len(a)), float64(len(b)))
	
	return 1.0 - distance/maxLen
}

func FuzzyMatch(a, b string, threshold float64) bool {
	similarity := NormalizedDamerauLevenshtein(a, b)
	return similarity >= threshold
}

func TokenizedFuzzySearch(query, target string, threshold float64) bool {
	query = strings.ToLower(query)
	target = strings.ToLower(target)
	
	queryTokens := cleanAndTokenize(query)
	targetTokens := cleanAndTokenize(target)
	
	if len(queryTokens) == 0 || len(targetTokens) == 0 {
		return false
	}
	
	if len(query) <= 3 {
		threshold = 0.95
	}
	
	if strings.Contains(target, query) {
		return true
	}
	
	matchCount := 0
	for _, qToken := range queryTokens {
		if len(qToken) <= 2 {
			continue
		}
		
		bestMatch := 0.0
		for _, tToken := range targetTokens {
			if len(tToken) <= 2 { 
				continue
			}
			
			similarity := NormalizedDamerauLevenshtein(qToken, tToken)
			bestMatch = math.Max(bestMatch, similarity)
		}
		
		if bestMatch >= threshold {
			matchCount++
		}
	}
	
	requiredMatches := math.Ceil(float64(len(queryTokens)) * 0.6)
	return float64(matchCount) >= requiredMatches
}

func cleanAndTokenize(s string) []string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsSpace(r) {
			return r
		}
		return ' '
	}, s)
	
	s = strings.Join(strings.Fields(s), " ")
	
	return strings.Split(s, " ")
}

func min(vals ...int) int {
	m := math.MaxInt
	for _, v := range vals {
		if v < m {
			m = v
		}
	}
	return m
}