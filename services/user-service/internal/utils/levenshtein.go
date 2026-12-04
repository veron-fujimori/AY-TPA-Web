package utils

import (
	"strings"
	"unicode/utf8"
)

func DamerauLevenshteinDistance(s1, s2 string) int {
	len1 := utf8.RuneCountInString(s1)
	len2 := utf8.RuneCountInString(s2)

	if len1 == 0 {
		return len2
	}
	if len2 == 0 {
		return len1
	}

	runes1 := []rune(s1)
	runes2 := []rune(s2)

	matrix := make([][]int, len1+1)
	for i := range matrix {
		matrix[i] = make([]int, len2+1)
	}

	for i := 0; i <= len1; i++ {
		matrix[i][0] = i
	}
	for j := 0; j <= len2; j++ {
		matrix[0][j] = j
	}

	for i := 1; i <= len1; i++ {
		for j := 1; j <= len2; j++ {
			cost := 0
			if runes1[i-1] != runes2[j-1] {
				cost = 1
			}

			matrix[i][j] = min(
				matrix[i-1][j]+1,
				matrix[i][j-1]+1,
				matrix[i-1][j-1]+cost,
			)
			if i > 1 && j > 1 && runes1[i-1] == runes2[j-2] && runes1[i-2] == runes2[j-1] {
				matrix[i][j] = min2(matrix[i][j], matrix[i-2][j-2]+cost)
			}
		}
	}

	return matrix[len1][len2]
}

func min(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}

func min2(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func IsSimilar(s1, s2 string, maxDistance int) bool {

	s1 = strings.ToLower(strings.TrimSpace(s1))
	s2 = strings.ToLower(strings.TrimSpace(s2))

	s1 = strings.ReplaceAll(s1, "_", " ")
	s2 = strings.ReplaceAll(s2, "_", " ")

	distance := DamerauLevenshteinDistance(s1, s2)
	return distance <= maxDistance
}

func GetSimilarityScore(s1, s2 string) float64 {
	if s1 == s2 {
		return 1.0
	}

	s1 = strings.ToLower(strings.TrimSpace(s1))
	s2 = strings.ToLower(strings.TrimSpace(s2))
	s1 = strings.ReplaceAll(s1, "_", " ")
	s2 = strings.ReplaceAll(s2, "_", " ")

	maxLen := len(s1)
	if len(s2) > maxLen {
		maxLen = len(s2)
	}

	if maxLen == 0 {
		return 1.0
	}

	distance := DamerauLevenshteinDistance(s1, s2)
	return 1.0 - float64(distance)/float64(maxLen)
}
