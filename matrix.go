package gmm02

func CanMultiply(a [][]float64, b [][]float64) bool {
	if a == nil || a[0] == nil || b == nil {
		return false
	}

	return len(a[0]) == len(b)
}

func MultiplyScalar(x float64, a [][]float64) [][]float64 {
	b := make([][]float64, len(a))
	for i := 0; i < len(b); i++ {
		b[i] = make([]float64, len(a[i]))
		for j := 0; j < len(b[i]); j++ {
			b[i][j] = x * a[i][j]
		}
	}

	return b
}

func Multiply(a [][]float64, b [][]float64) [][]float64 {
	if len(a[0]) != len(b) {
		panic("it is impossible to multiply the matrices")
	}

	l, n, m := len(a), len(b[0]), len(a[0])

	c := make([][]float64, l)
	for i := 0; i < l; i++ {
		c[i] = make([]float64, n)
	}

	for i := 0; i < l; i++ {
		for r := 0; r < m; r++ {
			for j := 0; j < n; j++ {
				c[i][j] += a[i][r] * b[r][j]
			}
		}
	}

	return c
}

func Transponse(a [][]float64) [][]float64 {
	b := make([][]float64, len(a[0]))
	for i := 0; i < len(a[0]); i++ {
		b[i] = make([]float64, len(a))
	}

	for i := 0; i < len(a); i++ {
		for j := 0; j < len(a[0]); j++ {
			b[j][i] = a[i][j]
		}
	}

	return b
}
