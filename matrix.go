package gmm02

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
