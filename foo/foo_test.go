package foo

import "testing"

func Test_add(t *testing.T) {
	if add(2, 2) != 4 {
		t.Error("2+2=4")
	}
	if add(2, 3) != 5 {
		t.Error("2+3=5")
	}
}
