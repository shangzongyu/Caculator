package calculator_test

import (
	"testing"

	"github.com/shangzongyu/Caculator/internal/calculator"
)

func TestKeySequences(t *testing.T) {
	for _, test := range []struct{ keys, want string }{
		{"", "0"},
		{"2+3*4=", "20"},
		{"8+*2=", "16"},
		{"9-12=/2=", "-1.5"},
		{"0.1+0.2=", "0.3"},
		{"9007199254740993-9007199254740992=", "1"},
		{"9999999999999999999+1=", "10000000000000000000"},
		{"0.10000000000000001-0.1=", "0.00000000000000001"},
		{"1.-.5=", "0.5"},
		{"2+3==", "5"},
		{"2+3=4", "4"},
		{"2+\b=1=", "3"},
		{"12.30\b", "12.3"},
		{"001..00", "1.00"},
		{"1/0=", "Error"},
		{"0/0=*3", "3"},
		{"7/0=\b", "0"},
		{"7/0=.4", "0.4"},
		{"4*5\x1b2=", "2"},
		{"123456789012345678901", "1234567890123456789"},
		{"1/3=", "0.333333333333333"},
		{"1/3=*3=", "1"},
		{"1/3=*3000000000000000000=", "1000000000000000000"},
		{"0.00000000000000001*0.00000000000000001=", "1e-34"},
	} {
		t.Run(test.keys, func(t *testing.T) {
			var calc calculator.Calculator
			for _, key := range test.keys {
				calc.Press(key)
			}
			if got := calc.Display(); got != test.want {
				t.Errorf("display = %q, want %q", got, test.want)
			}
		})
	}
}

func TestDisplayState(t *testing.T) {
	for _, test := range []struct {
		keys, display, operand string
		operator               rune
		hasError               bool
	}{
		{keys: "", display: "0"},
		{keys: "12.00", display: "12.00"},
		{keys: "12.00+", display: "12.00", operand: "12", operator: '+'},
		{keys: "12+3", display: "3", operand: "12", operator: '+'},
		{keys: "12+*", display: "12", operand: "12", operator: '*'},
		{keys: "12+3*", display: "15", operand: "15", operator: '*'},
		{keys: "1/3=*", display: "0.333333333333333", operand: "0.333333333333333", operator: '*'},
		{keys: "12+3=", display: "15"},
		{keys: "1/0=", display: "Error", hasError: true},
		{keys: "1/0=+", display: "Error", hasError: true},
		{keys: "1/0=2", display: "2"},
		{keys: "1/0=.", display: "0."},
		{keys: "1/0=" + string(calculator.BackspaceKey), display: "0"},
		{keys: "12+" + string(calculator.ClearKey), display: "0"},
	} {
		t.Run(test.keys, func(t *testing.T) {
			var calc calculator.Calculator
			for _, key := range test.keys {
				calc.Press(key)
			}
			if got := calc.Display(); got != test.display {
				t.Errorf("display = %q, want %q", got, test.display)
			}
			if operand, operator := calc.Pending(); operand != test.operand || operator != test.operator {
				t.Errorf("pending = (%q, %q), want (%q, %q)", operand, operator, test.operand, test.operator)
			}
			if got := calc.HasError(); got != test.hasError {
				t.Errorf("error = %v, want %v", got, test.hasError)
			}
		})
	}
}
