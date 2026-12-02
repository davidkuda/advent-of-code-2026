package main

import (
	"testing"
)

func TestTravelDistance(t *testing.T) {
	var tests = []struct {
		input    string
		expected int
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
		{"roggyrgyoyvyy", 50},
		//   {"r o g g y r g y o y v y y", 35},
		// 6 1 2 6 5 4 3 5 5 1 4 3 6 = 51
	}

	for _, test := range tests {
		sol := travelDistance([]byte(test.input))
		if sol != test.expected {
			t.Fatalf("%s: expected %d, got %d", test.input, test.expected, sol)
		}
		t.Logf("correct: %s => %d", test.input, test.expected)
	}
}

func TestMaxDistance(t *testing.T) {
	var tests = []struct {
		input    string
		expected int
	}{
		// rybryb => rrbbyy
		{"yvyvo", 25},
		{"rybryb", 32},
		// {"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
		{
			"roggyrgyoyvyyrvyrgovrrvrgorgvrrygroyyorvgryggvrygoryoyygovrorvrvgrorgygyrvryoroorryryrgrrorvrrgrgrrvrrvgvggryoyoyvyrvrrroyrrgvorvyrrvgyggroggrrrrgyrgvgvvgvrrvrgryoogrvrrryvvgyrryorrvygrrrrrrryrorrgvoyoyyygvrrrgoyyrrrgygvoogyrvrrrygrgrooovogrryrggrvvrygygvrgrggggryrrrorygvyyrrgrrrgvyyoryvorvrgryrrrryyvrorrggryyyvrrrgovyvoogvgyorroyrvyyyvgyygorryoygrogrrrvgrvgvygovyygrvrrrrvgyyvgooryrrrryyroyorrrooogyyrrgogyvgygvoogrrvoygvvyrgvoororrvgroooovgoogrroggvvroryyyoyoyvyvvyrrvyggvoygyygoygvryyyvgyvrrgyggrryovryvyrrrrrorvrgrggvgyygogyrovrvogrvorgryrrvvgvgrvygrgyrrrvroyvovoggrgvrvrrgryrryrrggggrgvrgvyyogoygrrrygoryrvyrrryorrrrovgvrrryrorvgyygrvvggyvvygyvyyyggrvryyoorrrgvryrrvgrgvgyoryoryrogvrvyorgoggryoryrryyvrggrygvygooryggogyyggygggrrrrrvyrrgrgorgyvoryrrgrorooogrgvyrgyorvvgyoogrorrryrovogoovoogyggrgvgyygvrrvgrooygrggoovvyvrrgorrgorgryrygrrgvryrvrvrrvvrgvyrrorrorvgroorgryrrrrgvgygrrgoyggooryyrgggyoorovrygrrovgrygyoyo",
			5515,
		},
	}

	for _, test := range tests {
		t.Log("---------------------------------------")
		t.Log("testing maxDistance with", test.input)
		sol := maxDistance([]byte(test.input))
		if sol != test.expected {
			t.Fatalf("%s: expected %d, got %d", test.input, test.expected, sol)
		}
		t.Logf("correct: %s => %d", test.input, test.expected)
	}
}
