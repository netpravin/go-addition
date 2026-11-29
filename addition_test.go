package addition

import "testing"

func TestAdd(t *testing.T) {
	result := Add(10, 20)

	if result != 30 {
		t.Errorf("Expected 30, got %d", result)
	}
}

func TestSubtract(t *testing.T) {
	result := subtract(20, 10)

	if result != 10 {
		t.Errorf("Expected 10, got %d", result)
	}
}

func TestAddMultiple(t *testing.T) {
	result := AddMultiple(10, 20, 30, 40)

	if result != 100 {
		t.Errorf("Expected 100, got %d", result)
	}
}
