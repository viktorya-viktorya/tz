package main

import "fmt"

func main() {
	a := [4]int{5, 1, 2, 5}
	b := [6]int{4, 2, 5, 1, 1, 2}
	fmt.Print("[")
	fmt.Print(a[0])
	for i := 1; i < 3; i++ {
		if a[i] != a[i-1] {
			fmt.Print(", ")
		}
		fmt.Print(a[i])
	}
	fmt.Print("]")
	fmt.Print(", ")
	fmt.Print("[")
	fmt.Print(b[0])
	for q := 1; q < 5; q++ {
		if b[q] != b[q-1] {
			fmt.Print(", ")
			fmt.Print(b[q])
		}
	}
	fmt.Print("]")
}

package main

import "fmt"

func main() {
	a := [4]int{5, 1, 2, 5}
	b := [6]int{4, 2, 5, 1, 1, 2}
	fmt.Print("[")
	fmt.Print(a[0])
	for i := 1; i < 3; i++ {
		proverka := false
		for q := 0; q < 6; q++ {
			if a[i] == b[q] {
				proverka = true
			}
		}
		if proverka == true {
			fmt.Print(", ")
			fmt.Print(a[i])
		}
	}
	fmt.Print("]")
}


package main

import "fmt"

func main() {
	a := [4]int{5, 1, 2, 5}
	b := [6]int{4, 2, 5, 1, 1, 2}
	vse := [10]int{a[0], a[1], a[2], a[3], b[0], b[1], b[2], b[3], b[4], b[5]}
	fmt.Print("[")
	pervoe := true
	for i := 0; i < 10; i++ {
		tekushee := vse[i]
		bylo := false
		for q := 0; q < i; q++ {
			if vse[q] == tekushee {
				bylo = true
			}
		}
		if bylo == false {
			if pervoe == false {
				fmt.Print(", ")
			}
			fmt.Print(tekushee)
			pervoe = false
		}
	}
	fmt.Print("]")
}