package hasher

import "math"

func GetHashes(complexMatrix [][]complex64) []int64 {
	highscores := make([][5]float64, len(complexMatrix))
	points := make([][5]int64, len(complexMatrix))

	hashes := make([]int64, len(complexMatrix))

	for t := range len(complexMatrix) {
		for freq := range 300 {
			mag := math.Log(float64(getMagnitudeSquared(complexMatrix[t][freq])) + 1)

			index := getIndex(freq)

			if mag > highscores[t][index] {
				points[t][index] = int64(freq)
				highscores[t][index] = mag
			}
		}

		h := hash(points[t][0], points[t][1], points[t][2], points[t][3])
		hashes = append(hashes, h)
	}

	return hashes
}

var RANGE = [5]int{40, 80, 120, 180, 300}

func getIndex(freq int) int {
	i := 0
	for RANGE[i] < freq {
		i++
	}
	return i
}

func getMagnitudeSquared(c complex64) float32 {
	return real(c)*real(c) + imag(c)*imag(c)
}

const FuzFactor int64 = 2

func hash(p1 int64, p2 int64, p3 int64, p4 int64) int64 {
	return (p4-p4%FuzFactor)*100_000_000 + (p3-p3%FuzFactor)*100_000 + (p2-p2%FuzFactor)*100 + (p1 - p1%FuzFactor)
}
