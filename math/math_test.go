package math

import "testing"

func TestMin(t *testing.T) {
	got := Min(10, 5, 20)
	want := 5.0
	if got != want {
		t.Errorf("Min(10, 5, 20) = %f; want %f", got, want)
	}
}

func TestAverage(t *testing.T) {
	got := Average(1, 2, 3)
	want := 2.0
	if got != want {
		t.Errorf("Average(1, 2, 3) = %f; want %f", got, want)
	}
}

func TestSolveLinear(t *testing.T) {
	// Тест звичайного рівняння 2x - 4 = 0 => x = 2
	got, err := SolveLinear(2, -4)
	want := 2.0
	if err != nil || got != want {
		t.Errorf("SolveLinear(2, -4) = %f, %v; want %f, nil", got, err, want)
	}

	// Тест помилки (ділення на нуль)
	_, err = SolveLinear(0, 5)
	if err == nil {
		t.Error("Очікувалась помилка при a=0, але її немає")
	}
}
