package fft

import "math"

const WindowSize = 1024

func cfromreal(f float32) complex64 {
	return complex(f, 0)
}

func fftAnalyze(in []float32, out *[]complex64, n int) {
	for i := range n {
		(*out)[i] = cfromreal(in[i])
	}

	j := 0
	for i := 1; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			temp := (*out)[i]
			(*out)[i] = (*out)[j]
			(*out)[j] = temp
		}
	}

	for len := 2; len <= n; len <<= 1 {
		ang := 2.0 * math.Pi / float64(len)
		wlen := complex(float32(math.Cos(ang)), float32(math.Sin(ang)))
		for i := 0; i < n; i += len {
			w := cfromreal(1)
			for j := 0; j < len/2; j++ {
				u := (*out)[i+j]
				v := (*out)[i+j+len/2] * w
				(*out)[i+j] = u + v
				(*out)[i+j+len/2] = u - v
				w = w * wlen
			}
		}
	}
}

func GetComplexMatrix(data []float32) [][]complex64 {
	chunkCount := int(math.Ceil(float64(len(data)) / WindowSize))

	var complexMatrix [][]complex64

	for i := range chunkCount {
		out := make([]complex64, WindowSize)

		// Handling window of different sizes
		var preparedIn []float32
		if (i+1)*WindowSize <= len(data) {
			preparedIn = data[i*WindowSize : (i+1)*WindowSize]
		} else {
			preparedIn = append(data[i*WindowSize:], make([]float32, WindowSize-(len(data)%WindowSize))...)
		}

		// Applying hanning window to reduce phantom frequencies
		for i := range WindowSize {
			t := float64(i) / (WindowSize - 1)
			hann := 0.5 - 0.5*math.Cos(float64(2.0*math.Pi*t))
			preparedIn[i] = preparedIn[i] * float32(hann)
		}

		// Performing fft
		fftAnalyze(preparedIn[:], &out, len(out))

		// storing results of fft
		complexMatrix = append(complexMatrix, out)
	}

	return complexMatrix
}
