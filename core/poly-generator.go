package core

import (
	"fmt"
	"math"
)

type Term struct {
	// alpha
	A int

	// coeficient
	C int

	// expoent
	E int

	// deleted
	D bool
}

func (t Term) String() string {
	if t.D {
		// return ""
	}
	return fmt.Sprintf("a: %d, c: %d, e:%d, d: %v\n", t.A, t.C, t.E, t.D)
}

func Xor(fPolyN PolyN, sPolyN PolyN) PolyN {
	larger, smaller := func() (PolyN, PolyN) {
		if len(fPolyN) > len(sPolyN) {
			return fPolyN, sPolyN
		}
		return sPolyN, fPolyN
	}()
	target := 0
	for i, fterm := range larger {
		for _, sterm := range smaller {
			if fterm.E == sterm.E {
				if i == target {
					fmt.Printf("Xoring: \n%swith \n%s\n", fterm, sterm)
				}
				termAlphaInt := AlphaMap[fterm.A]
				nextTermAlphaInt := AlphaMap[sterm.A]
				coeficient := termAlphaInt ^ nextTermAlphaInt
				updatedAlpha := LogTable[coeficient]
				fterm.A = updatedAlpha
				fterm.C = int(coeficient)
				if i == target {
					fmt.Printf("Xoring Result: %s\n", fterm)
				}
				continue
			}
		}
	}
	larger[0].D = true
	return removeTerms(larger)
}

func Multiply(term *Term, polyN PolyN) PolyN {
	newPolyN := PolyN{}
	for _, pterm := range polyN {
		newTerm := &Term{A: term.A + pterm.A, C: term.C, E: pterm.E}
		newPolyN = append(newPolyN, newTerm)
	}

	for i, term := range newPolyN {
		if term.A > 255 {
			term.A = term.A % 255
		}

		for y, nextTerm := range newPolyN {
			// Skip the same term
			if y == i {
				continue
			}

			if term.D || nextTerm.D {
				continue
			}
			if nextTerm.E == term.E {
				termAlphaInt := AlphaMap[term.A]
				nextTermAlphaInt := AlphaMap[nextTerm.A]
				finalAlphaInt := termAlphaInt ^ nextTermAlphaInt
				term.A = LogTable[finalAlphaInt]
				nextTerm.D = true
				continue
			}
		}

	}

	for _, term := range newPolyN {
		term.C = int(AlphaMap[term.A])
	}
	return removeTerms(newPolyN)
}

type PolyN = []*Term

func PolyGenerator(codewords int) PolyN {
	i := 1
	currentPolyN := generatePolyN(i)

	for {
		if i == codewords {
			return currentPolyN
		}

		nextPolyN := generatePolyN(i + 1)

		newPolyN := PolyN{}
		for _, term := range currentPolyN {
			for _, sterm := range nextPolyN {
				newTerm := &Term{A: term.A + sterm.A, C: term.C, E: term.E + sterm.E}
				newPolyN = append(newPolyN, newTerm)
			}
		}

		for i, term := range newPolyN {
			if term.A > 255 {
				newA := term.A%256 + int(math.Floor(float64(term.A/256)))
				term.A = newA
			}
			for y, nextTerm := range newPolyN {
				// Skip the same term
				if y == i {
					continue
				}

				if term.D || nextTerm.D {
					continue
				}
				if nextTerm.E == term.E {
					termAlphaInt := AlphaMap[term.A]
					nextTermAlphaInt := AlphaMap[nextTerm.A]
					finalAlphaInt := termAlphaInt ^ nextTermAlphaInt
					term.A = LogTable[finalAlphaInt]

					nextTerm.D = true
					continue
				}
			}

		}
		currentPolyN = removeTerms(newPolyN)
		i++
	}
	return currentPolyN
}

func removeTerms(s PolyN) PolyN {
	terms := PolyN{}
	for _, term := range s {
		if term.D == false {
			terms = append(terms, term)
		}
	}
	return terms
}

func generatePolyN(n int) PolyN {
	firstTerm := &Term{A: 0, C: 1, E: 1}
	secondTerm := &Term{A: n - 1, C: 1, E: 0}

	return PolyN{firstTerm, secondTerm}
}
