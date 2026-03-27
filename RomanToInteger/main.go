package main

import "fmt"

func romanToInt(s string) int {
	dictionary := map[rune]int{
		'I': 1,
		'V': 5,
		'X': 10,
		'L': 50,
		'C': 100,
		'D': 500,
		'M': 1000,
	}

	result := 0
	for i := 0; i < len(s)-1; i++ {
		if dictionary[rune(s[i])] < dictionary[rune(s[i+1])] {
			result -= dictionary[rune(s[i])]
		} else {
			result += dictionary[rune(s[i])]
		}
	}

	return result + dictionary[rune(s[len(s) - 1])]
}

func main() {
	romans := []string{
		"XIII",
		"XXI",
		"LXIII",
		"IX",
	}

	for _, roman := range romans {
		fmt.Printf("%d\n", romanToInt(roman))
	}
}
