package gmm02

type Matrix [][]float64

func CanMultiply(a Matrix, b Matrix) bool {
	if a == nil || a[0] == nil || b == nil {
		return false
	}

	return len(a[0]) == len(b)
}

func MultiplyScalar(x float64, a Matrix) Matrix {
	b := make(Matrix, len(a))
	for i := 0; i < len(b); i++ {
		b[i] = make([]float64, len(a[i]))
		for j := 0; j < len(b[i]); j++ {
			b[i][j] = x * a[i][j]
		}
	}

	return b
}

func Multiply(a Matrix, b Matrix) Matrix {
	if len(a[0]) != len(b) {
		panic("it is impossible to multiply the matrices")
	}

	l, n, m := len(a), len(b[0]), len(a[0])

	c := make(Matrix, l)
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
