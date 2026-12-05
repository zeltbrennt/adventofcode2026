// Package day05
package day05

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"aoc26/internal/deque"
)

func Solve(input string) (int, int) {
	part1 := getAllNumbers(input, 3)
	part2 := getAllNumbers(input, -1)
	return part1, part2
}

func getAllNumbers(input string, maxPress int) int {
	microwave := parseInput(input)
	numbers := make(map[int]bool)
	queue := deque.New[[]Button]()
	for _, b := range microwave.Buttons {
		queue.PushBack([]Button{b})
	}
	for !queue.IsEmpty() {
		buttons, _ := queue.PopFront()
		if maxPress > 0 && len(buttons) > maxPress {
			break
		}
		for _, button := range buttons {
			button.Press()
		}
		number, err := strconv.Atoi(microwave.Display())
		if err != nil {
			panic(err)
		}
		microwave.reset()
		if numbers[number] {
			continue
		}
		numbers[number] = true
		for _, b := range microwave.Buttons {
			next := append(slices.Clone(buttons), b)
			queue.PushBack(next)
		}
	}
	var answer int
	for number := range numbers {
		answer += number
	}
	return answer
}

func parseInput(input string) *Microwave {
	list := strings.Split(input, " ")
	m := newMicrowave()
	for _, s := range list {
		m.AddButton(newButton(s, m))
	}
	return m
}

func newMicrowave() *Microwave {
	init := "0"
	buttons := make([]Button, 0)
	m := Microwave{display: &init, Buttons: buttons}
	return &m
}

func newButton(code string, m *Microwave) Button {
	button := Button{Code: code}
	re, _ := regexp.Compile("[0-9]+")
	if code == "[oct]" {
		button.Press = func() {
			value := m.Display()
			numeric, err := strconv.Atoi(value)
			if err != nil {
				panic(err)
			}
			newValue := fmt.Sprintf("%o", numeric)
			if len(newValue) <= 4 {
				m.updateDisplay(newValue)
			}
		}
	} else if code == "[bksp]" {
		button.Press = func() {
			value := m.Display()
			if len(value) == 1 {
				value = "0"
			} else {
				value = value[:len(value)-1]
			}
			m.updateDisplay(value)
		}
	} else if strings.Contains(code, "->") {
		numbers := re.FindAllString(code, -1)
		find := numbers[0]
		replace := numbers[1]
		button.Press = func() {
			value := m.Display()
			value = strings.ReplaceAll(value, find, replace)
			m.updateDisplay(value)
		}

	} else if strings.Contains(code, "/") {
		value := re.FindString(code)
		number, err := strconv.Atoi(value)
		if err != nil {
			panic(err)
		}
		button.Press = func() {
			displayNumber, err := strconv.Atoi(m.Display())
			if err != nil {
				panic(err)
			}
			displayNumber /= number
			m.updateDisplay(fmt.Sprintf("%d", displayNumber))
		}
	} else if strings.Contains(code, "*") {
		value := re.FindString(code)
		number, err := strconv.Atoi(value)
		if err != nil {
			panic(err)
		}
		button.Press = func() {
			displayNumber, err := strconv.Atoi(m.Display())
			if err != nil {
				panic(err)
			}
			displayNumber *= number
			newValue := fmt.Sprintf("%d", displayNumber)
			if len(newValue) <= 4 {
				m.updateDisplay(newValue)
			}
		}
	} else {
		value := re.FindString(code)
		button.Press = func() {
			if m.Display() == "0" {
				m.updateDisplay(value)
			} else {
				newValue := m.Display() + value
				if len(newValue) <= 4 {
					m.updateDisplay(newValue)
				}
			}
		}
	}
	return button
}

type Button struct {
	Code  string
	Press func()
}
type Microwave struct {
	Buttons []Button
	display *string
}

func (m *Microwave) updateDisplay(newValue string) {
	m.display = &newValue
}

func (m *Microwave) reset() {
	m.updateDisplay("0")
}

func (m *Microwave) Display() string {
	return *m.display
}

func (m *Microwave) AddButton(b Button) {
	m.Buttons = append(m.Buttons, b)
}
