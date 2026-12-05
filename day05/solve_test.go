package day05

import (
	"testing"
)

func TestAppendButton(t *testing.T) {
	m := newMicrowave()
	b := newButton("[3]", m)
	b.Press()
	exp := "3"
	if m.Display() != exp {
		t.Errorf("wanted %q, got %q", exp, m.Display())
	}
	b.Press()
	exp = "33"
	if m.Display() != exp {
		t.Errorf("wanted %q, got %q", exp, m.Display())
	}
}

func TestMultiplyButton(t *testing.T) {
	m := newMicrowave()
	b := newButton("[*11]", m)
	b.Press()
	exp := "0"
	if m.Display() != exp {
		t.Errorf("wanted %q, got %q", exp, m.Display())
	}
	m.updateDisplay("123")
	b.Press()
	exp = "1353"
	if m.Display() != exp {
		t.Errorf("wanted %q, got %q", exp, m.Display())
	}
}

func TestDivideButton(t *testing.T) {
	m := newMicrowave()
	m.updateDisplay("118")
	b := newButton("[/7]", m)
	b.Press()
	exp := "16"
	if m.Display() != exp {
		t.Errorf("wanted %q, got %q", exp, m.Display())
	}
	b.Press()
	exp = "2"
	if m.Display() != exp {
		t.Errorf("wanted %q, got %q", exp, m.Display())
	}
}

func TestReplaceButton(t *testing.T) {
	m := newMicrowave()
	m.updateDisplay("101")
	b := newButton("[1->8]", m)
	b.Press()
	exp := "808"
	if m.Display() != exp {
		t.Errorf("wanted %q, got %q", exp, m.Display())
	}
	m.updateDisplay("0")
	b = newButton("[0->8]", m)
	b.Press()
	exp = "8"
	if m.Display() != exp {
		t.Errorf("wanted %q, got %q", exp, m.Display())
	}
}

func TestOctButton(t *testing.T) {
	m := newMicrowave()
	m.updateDisplay("123")
	b := newButton("[oct]", m)
	b.Press()
	exp := "173"
	if m.Display() != exp {
		t.Errorf("wanted %q, got %q", exp, m.Display())
	}
	b.Press()
	exp = "255"
	if m.Display() != exp {
		t.Errorf("wanted %q, got %q", exp, m.Display())
	}
}

func TestBackspaceButton(t *testing.T) {
	m := newMicrowave()
	m.updateDisplay("26")
	b := newButton("[bksp]", m)
	b.Press()
	exp := "2"
	if m.Display() != exp {
		t.Errorf("wanted %q, got %q", exp, m.Display())
	}
	b.Press()
	exp = "0"
	if m.Display() != exp {
		t.Errorf("wanted %q, got %q", exp, m.Display())
	}
	b.Press()
	exp = "0"
	if m.Display() != exp {
		t.Errorf("wanted %q, got %q", exp, m.Display())
	}
}

func TestPart1(t *testing.T) {
	input := "[9] [*9] [/2] [1->9] [oct] [bksp]"
	expected := 4268
	got := getAllNumbers(input, 3)
	if expected != got {
		t.Errorf("expected %d, got %d", expected, got)
	}
}

func TestPart2(t *testing.T) {
	input := "[9] [*9] [/2] [1->9] [oct] [bksp]"
	expected := 4268
	got := getAllNumbers(input, 3)
	if expected != got {
		t.Errorf("expected %d, got %d", expected, got)
	}
}
