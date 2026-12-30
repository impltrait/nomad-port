package domain

import (
	"slices"
	"strings"
	"testing"
)

func TestNormalizeTags(t *testing.T) {
	got := NormalizeTags([]string{" Go ", "PostgreSQL", "go", "Next JS", "  ", strings.Repeat("a", 40)}, 3)
	want := []string{"go", "postgresql", "next-js"}
	if !slices.Equal(got, want) {
		t.Fatalf("NormalizeTags() = %v, want %v", got, want)
	}
}

func TestIsValidUSCC(t *testing.T) {
	if !IsValidUSCC("91330106MA2G12345X") {
		t.Fatal("expected valid USCC to pass")
	}
	if IsValidUSCC("12345") {
		t.Fatal("expected short USCC to fail")
	}
}

func TestComputeTrustScore(t *testing.T) {
	if s := ComputeTrustScore("verified", false, 5, 0); s != 92 {
		t.Fatalf("got %d, want 92", s)
	}
	if s := ComputeTrustScore("verified", true, 0, 2); s != 40 {
		t.Fatalf("got %d, want 40", s)
	}
	if s := ComputeTrustScore("blacklisted", true, 0, 5); s != 0 {
		t.Fatalf("got %d, want 0 (clamped)", s)
	}
}
