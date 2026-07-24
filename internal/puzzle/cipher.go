package puzzle

import (
	"math/rand/v2"
	"strings"
)

func buildMapping(seed int64) map[rune]rune {
	letters := []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	shuffled := make([]rune, len(letters))
	copy(shuffled, letters)

	r := rand.New(rand.NewPCG(uint64(seed), 0xcafe))
	r.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })

	for i := range letters {
		if shuffled[i] == letters[i] {
			j := (i + 1) % len(letters)
			shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
		}
	}

	m := make(map[rune]rune, len(letters))
	for i, plain := range letters {
		m[plain] = shuffled[i]
	}
	return m
}

func apply(plain string, m map[rune]rune) string {
	var b strings.Builder
	for _, c := range strings.ToUpper(plain) {
		if enc, ok := m[c]; ok {
			b.WriteRune(enc)
		} else {
			b.WriteRune(c)
		}
	}
	return b.String()
}

func reverseMapping(m map[rune]rune) map[string]string {
	rev := make(map[string]string, len(m))
	for plain, cipher := range m {
		rev[string(cipher)] = string(plain)
	}
	return rev
}

func pickRevealed(mapping map[string]string, cipherText string, difficulty Difficulty) []string {
	present := make(map[string]bool)
	for _, c := range cipherText {
		if c >= 'A' && c <= 'Z' {
			present[string(c)] = true
		}
	}

	keys := make([]string, 0, len(present))
	for k := range present {
		keys = append(keys, k)
	}

	revealCount := map[Difficulty]int{
		Easy:   len(keys) / 3,
		Medium: len(keys) / 5,
		Hard:   1,
	}[difficulty]

	if revealCount < 1 {
		revealCount = 1
	}

	revealed := make([]string, 0, revealCount)
	seen := make(map[string]bool)
	for _, k := range keys {
		if len(revealed) >= revealCount {
			break
		}
		if !seen[k] {
			seen[k] = true
			revealed = append(revealed, k)
		}
	}
	return revealed
}

func creditsFor(d Difficulty) int {
	switch d {
	case Easy:
		return 3
	case Medium:
		return 5
	case Hard:
		return 8
	}
	return 3
}

func Encode(plain string, seed int64, difficulty Difficulty, theme string) Puzzle {
	m := buildMapping(seed)
	upper := strings.ToUpper(plain)
	cipher := apply(upper, m)
	cipherToPlain := reverseMapping(m)
	revealed := pickRevealed(cipherToPlain, cipher, difficulty)

	return Puzzle{
		CipherText:    cipher,
		PlainText:     upper,
		Mapping:       cipherToPlain,
		RevealedKeys:  revealed,
		Difficulty:    difficulty,
		Theme:         theme,
		CreditsReward: creditsFor(difficulty),
	}
}
