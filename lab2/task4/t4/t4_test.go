package t4

import "testing"

func TestMinValue(t *testing.T) {
	var m = MinValue(1, 2, 3)
	var res float32 = 1
	if m != res {
		t.Errorf("Тест не пройдено. Результат - %f, а вірний - %f", m, res)
	}
}

func TestMeanValue(t *testing.T) {
	var m = MeanValue(1, 2, 3)
	var res float32 = 2
	if m != res {
		t.Errorf("Тест не пройдено. Результат - %f, а вірний - %f", m, res)
	}
}

func TestEquationOfFist(t *testing.T) {
	var eq = EquationOfFist(1, 2, 3)
	var res float32 = 5
	if eq != res {
		t.Errorf("Тест не пройдено. Результат - %f, а вірний - %f", eq, res)
	}
}
