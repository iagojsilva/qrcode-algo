package core

import (
	"fmt"
	"math"
)

type Term struct {
	// alpha
	a int

	// coeficient
	c int

	// expoent
	e int

	// deleted
	d bool
}

func (t Term) String() string {
	if t.d {
		return ""
	}
	return fmt.Sprintf("A: %d, C: %d, E:%d\n", t.a, t.c, t.e)
}

type PolyN = []*Term

func PolyGenerator(codewords int) PolyN {
	i := 1
	currentPolyN := generatePolyN(i)
	for {
		if i == codewords {
			return currentPolyN
		}

		nextPolyN := generatePolyN(i+1)

		if i == 9 {
			fmt.Printf("nextPolyN: %s\n", nextPolyN)
		}

		newPolyN := PolyN{}
		for _, term := range currentPolyN {
			for _, sterm := range nextPolyN {
				if i == 9 {
					fmt.Printf("multiplying currentPolyN %s by nextPolyN %s \n", term.String(), sterm.String())
				}
				newTerm := &Term{a: term.a + sterm.a, c: term.c, e: term.e + sterm.e}
				newPolyN = append(newPolyN, newTerm)
			}
		}


		if i == 9 {
			fmt.Printf("newPolyN: %s\n", newPolyN)
		}


		for i, term := range newPolyN {
			if term.a > 255 {
				fmt.Print("a greater than 255 ")
				fmt.Println(term.String())
				newA := term.a % 256 + int(math.Floor(float64(term.a / 256)))
				term.a = newA
				fmt.Print("a after module ")
				fmt.Println(term.String())
			}
			for y, nextTerm := range newPolyN {
				// Skip the same term
				if y == i {
					continue
				}

				if term.d || nextTerm.d {
					continue
				}
				if nextTerm.e == term.e {
					termAlphaInt := AlphaMap[term.a]
					nextTermAlphaInt := AlphaMap[nextTerm.a]
					finalAlphaInt := termAlphaInt ^ nextTermAlphaInt
					term.a = LogTable[finalAlphaInt]
					nextTerm.d = true
					continue
				}
			}

		}
		currentPolyN = removeTerms(newPolyN)
		fmt.Printf("currentPolyN: %s\n", currentPolyN)
		i++
	}
	return currentPolyN
}


func removeTerms(s PolyN) PolyN {
	terms := PolyN{}
	for _, term := range s {
		if term.d == false {
			terms = append(terms, term)
		}
	}
	return terms
}

func generatePolyN(n int) PolyN {
	firstTerm := &Term{a: 0, c: 1, e: 1}
	secondTerm := &Term{a: n-1, c: 1, e: 0}

	return PolyN{firstTerm, secondTerm}
}
