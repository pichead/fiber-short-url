package generate

import "testing"

func TestGenerateRandomString(t *testing.T) {

	expectedLength := 8

	g := NewGenerator()

	randomString := g.GenerateRandomString(expectedLength)

	if len(randomString) != expectedLength {
		t.Errorf("Expected length %d, but got %d", expectedLength, len(randomString))
	}

}

func TestGenerateRandomStringOfNumbers(t *testing.T) {
	expectedLength := 6

	g := NewGenerator()

	randomString := g.GenerateRandomStringOfNumbers(expectedLength)

	if len(randomString) != expectedLength {
		t.Errorf("Expected length %d, but got %d", expectedLength, len(randomString))
	}

	for _, char := range randomString {
		if char < '0' || char > '9' {
			t.Errorf("Expected only numbers, but got %c", char)
		}
	}
}
