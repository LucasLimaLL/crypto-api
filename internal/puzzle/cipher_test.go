package puzzle

import (
	"strings"
	"testing"
)

func TestEncodeDecodesCorrectly(t *testing.T) {
	p := Encode("VAMOS JOGAR", 42, Easy, "teste")

	if p.PlainText != "VAMOS JOGAR" {
		t.Fatalf("plain text mismatch: got %q", p.PlainText)
	}
	if p.CipherText == p.PlainText {
		t.Fatal("cipher should differ from plain text")
	}
	if len(p.CipherText) != len(p.PlainText) {
		t.Fatalf("length mismatch: plain=%d cipher=%d", len(p.PlainText), len(p.CipherText))
	}
	if len(p.RevealedKeys) == 0 {
		t.Fatal("expected at least one revealed key")
	}
}

func TestNoSelfMapping(t *testing.T) {
	m := buildMapping(99)
	for plain, cipher := range m {
		if plain == cipher {
			t.Fatalf("self-mapping found for %c", plain)
		}
	}
}

func TestSpacesPreserved(t *testing.T) {
	p := Encode("HELLO WORLD", 1, Easy, "test")
	parts := strings.Split(p.CipherText, " ")
	if len(parts) != 2 {
		t.Fatalf("expected 2 words in cipher, got %d: %q", len(parts), p.CipherText)
	}
}

func TestDifficultyRevealCount(t *testing.T) {
	easyP := Encode("VAMOS JOGAR AQUI AGORA BEM", 1, Easy, "t")
	hardP := Encode("VAMOS JOGAR AQUI AGORA BEM", 1, Hard, "t")
	if len(easyP.RevealedKeys) <= len(hardP.RevealedKeys) {
		t.Fatal("easy should reveal more keys than hard")
	}
}
