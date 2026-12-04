package day04

import (
	"math"
	"math/bits"
	"math/cmplx"
	"strconv"
	"strings"

	"aoc2026/aoc/parse"
)

func Solve(input string) (string, string, error) {
	lines := parse.NonEmptyLinesFromString(input)
	total := 0
	for _, line := range lines {
		total += repeatedPrefixLength(line)
	}
	partTwo := repeatedPrefixLength(strings.Join(lines, ""))
	return strconv.Itoa(total), strconv.Itoa(partTwo), nil
}

func repeatedPrefixLength(line string) int {
	barcode := []rune(line)
	if len(barcode) < 2 {
		return len(barcode)
	}
	conflicts := conflictCounts(barcode)

	// A period puts positions in the same slot at every multiple of its length.
	for period := 1; period < len(barcode); period++ {
		valid := true
		for distance := period; distance < len(barcode); distance += period {
			if conflicts[distance] > 0 {
				valid = false
				break
			}
		}
		if valid {
			return period
		}
	}
	return len(barcode)
}

// conflictCounts subtracts same-color pairs from known-color pairs at each distance.
func conflictCounts(barcode []rune) []int {
	// Zero padding prevents pairs from wrapping around the end of the barcode.
	size := 1 << bits.Len(uint(2*len(barcode)-2))
	mask := make([]complex128, size)
	spectrum := make([]complex128, size)
	positions := make(map[rune][]int)
	for i, color := range barcode {
		if color != '?' {
			mask[i] = 1
			positions[color] = append(positions[color], i)
		}
	}

	// Autocorrelation in the frequency domain is the squared magnitude.
	accumulate := func(sign float64) {
		fft(mask, false)
		for k, value := range mask {
			power := real(value)*real(value) + imag(value)*imag(value)
			spectrum[k] += complex(sign*power, 0)
		}
	}
	accumulate(1)
	for _, indices := range positions {
		clear(mask)
		for _, i := range indices {
			mask[i] = 1
		}
		accumulate(-1)
	}
	fft(spectrum, true)
	counts := make([]int, len(barcode))
	for distance := range counts {
		counts[distance] = int(math.Round(real(spectrum[distance])))
	}
	return counts
}

// fft applies an in-place radix-2 transform to a power-of-two length slice.
func fft(values []complex128, inverse bool) {
	n := len(values)
	width := bits.Len(uint(n)) - 1
	for i := range values {
		j := int(bits.Reverse(uint(i)) >> (bits.UintSize - width))
		if i < j {
			values[i], values[j] = values[j], values[i]
		}
	}

	angle := -2 * math.Pi
	if inverse {
		angle = -angle
	}
	for span := 2; span <= n; span *= 2 {
		half := span / 2
		for offset := 0; offset < half; offset++ {
			rotation := cmplx.Rect(1, angle*float64(offset)/float64(span))
			for i := offset; i < n; i += span {
				even, odd := values[i], rotation*values[i+half]
				values[i], values[i+half] = even+odd, even-odd
			}
		}
	}
	if inverse {
		for i := range values {
			values[i] /= complex(float64(n), 0)
		}
	}
}
