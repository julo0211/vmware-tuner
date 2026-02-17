package tuner

import (
	"strings"
	"testing"
)

func TestScanStream(t *testing.T) {
	input := `Line 1
Error: Out of memory
Line 3
Error: I/O error 1
Error: I/O error 2
Error: I/O error 3
Error: I/O error 4
Error: I/O error 5
Error: I/O error 6
Line 10`

	keywords := []string{"Out of memory", "I/O error"}
	reader := strings.NewReader(input)

	// We expect last 5 matches for "I/O error"
	// Note: scanStream is now available in the package
	matches, err := scanStream(reader, keywords, 5)
	if err != nil {
		t.Fatalf("scanStream failed: %v", err)
	}

	if len(matches["Out of memory"]) != 1 {
		t.Errorf("Expected 1 match for 'Out of memory', got %d", len(matches["Out of memory"]))
	}

	ioErrors := matches["I/O error"]
	if len(ioErrors) != 5 {
		t.Errorf("Expected 5 matches for 'I/O error', got %d", len(ioErrors))
	}

	// Check if we got the last 5
	expectedLast := "Error: I/O error 6"
	if ioErrors[len(ioErrors)-1] != expectedLast {
		t.Errorf("Expected last match to be '%s', got '%s'", expectedLast, ioErrors[len(ioErrors)-1])
	}

	// Check if the first one is correct (should be I/O error 2, since 1 fell off)
	expectedFirst := "Error: I/O error 2"
	if ioErrors[0] != expectedFirst {
		t.Errorf("Expected first match to be '%s', got '%s'", expectedFirst, ioErrors[0])
	}
}

func TestReadLastNLines(t *testing.T) {
	var sb strings.Builder
	for i := 0; i < 20; i++ {
		sb.WriteString("Line ")
		sb.WriteString(string(rune('A' + i))) // Line A, Line B...
		sb.WriteString("\n")
	}
	input := sb.String()

	reader := strings.NewReader(input)
	// Note: readLastNLines is now available in the package
	lastLines, err := readLastNLines(reader, 5)
	if err != nil {
		t.Fatalf("readLastNLines failed: %v", err)
	}

	if len(lastLines) != 5 {
		t.Errorf("Expected 5 lines, got %d", len(lastLines))
	}

	// Last line should be 'Line T' (index 19)
	// 'A' is 65. 'A'+19 = 'T'.
	expectedLast := "Line T"
	if lastLines[len(lastLines)-1] != expectedLast {
		t.Errorf("Expected last line '%s', got '%s'", expectedLast, lastLines[len(lastLines)-1])
	}
}
