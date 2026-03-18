package ascii

import (
	"strings"
	"testing"
)

// Test to correctly read the banner files
func TestBannerReader(t *testing.T) {
	banners := []string{"../banners/standard.txt", "../banners/shadow.txt", "../banners/thinkertoy.txt"}

	for _, b := range banners {
		lines, err := BannerReader(b)
		if err != nil {
			t.Errorf("Could not read %s: %v", b, err)
		}

		if len(lines) == 0 {
			t.Errorf("%s loaded but returned no line", b)
		} else if len(lines) != 856 {
			t.Errorf("%s File has been tampered with. Should have 856 lines", b)
		}

	}
}

// Test to check for wrong banner file name
func TestBannerReaderWrongBannerName(t *testing.T) {
	_, err := BannerReader("random.txt")
	if err == nil {
		t.Error("EXpected an error, got nil")
	}
}

// Test to check for the characters in the map
func TestBuildMap(t *testing.T) {
	lines, err := BannerReader("../banners/standard.txt")
	if err != nil {
		t.Error("Cannot read banner file")
	}

	asciiMap := BuildMap(lines)

	if len(asciiMap) != 95 {
		t.Error("The number ASCII characters is not equal to 95")
	}

	for char, art := range asciiMap {
		if len(art) != 8 {
			t.Errorf("Character %q has %d line. It should be 8", char, len(art))
		}
	}
}

// Test to check if we have the printable characters in the map
func TestMapContainsExpectedCharacters(t *testing.T) {
	lines, _ := BannerReader("../banners/standard.txt")
	asciiMap := BuildMap(lines)

	sample := "ABDabt !#?"

	for _, char := range sample {
		if _, ok := asciiMap[char]; !ok {
			t.Errorf("%q not available in the map", char)
		}
	}
}

// Test to confirm the upper and lowercase ASCII arts
func TestCheckUpperLowercaseDifferentArt(t *testing.T) {
	lines, _ := BannerReader("../banners/standard.txt")
	asciiMap := BuildMap(lines)

	upper := strings.Join(asciiMap['A'], "")
	lower := strings.Join(asciiMap['a'], "")

	if upper == lower {
		t.Error("Expected uppercase A and lowercase a to have different art")
	}
}
