package muf

import "math"

// cpow is pow() as glibc computes it (correctly rounded in practice): Go's math.Pow is off by one unit in the
// last place for about a third of the arguments, which would change pixels. It is computed in double-double
// arithmetic and rounded once.

type dd struct{ hi, lo float64 }

func twoSum(a, b float64) dd {
	s := a + b
	bb := s - a
	return dd{s, (a - (s - bb)) + (b - bb)}
}

func quickTwoSum(a, b float64) dd {
	s := a + b
	return dd{s, b - (s - a)}
}

func twoProd(a, b float64) dd {
	p := a * b
	return dd{p, math.FMA(a, b, -p)}
}

func ddAdd(a, b dd) dd {
	s := twoSum(a.hi, b.hi)
	t := twoSum(a.lo, b.lo)
	s.lo += t.hi
	s = quickTwoSum(s.hi, s.lo)
	s.lo += t.lo
	return quickTwoSum(s.hi, s.lo)
}

func ddMul(a, b dd) dd {
	p := twoProd(a.hi, b.hi)
	p.lo += a.hi*b.lo + a.lo*b.hi
	return quickTwoSum(p.hi, p.lo)
}

func ddMulF(a dd, b float64) dd {
	p := twoProd(a.hi, b)
	p.lo += a.lo * b
	return quickTwoSum(p.hi, p.lo)
}

func ddDiv(a, b dd) dd {
	q1 := a.hi / b.hi
	r := ddAdd(a, ddMulF(b, -q1))
	q2 := r.hi / b.hi
	r = ddAdd(r, ddMulF(b, -q2))
	q3 := r.hi / b.hi
	q := quickTwoSum(q1, q2)
	return ddAdd(q, dd{q3, 0})
}

var ln2dd = dd{6.931471805599452862e-01, 2.319046813846299558e-17}

// ddExp: exp of a double-double.
func ddExp(a dd) dd {
	if a.hi > 709 {
		return dd{math.Inf(1), 0}
	}
	if a.hi < -745 {
		return dd{0, 0}
	}
	k := math.Floor(a.hi/ln2dd.hi + 0.5)
	r := ddAdd(a, ddMulF(ln2dd, -k))
	// exp(r) = (exp(r/2^9))^(2^9), Taylor series for the small argument
	const sq = 9
	r = dd{math.Ldexp(r.hi, -sq), math.Ldexp(r.lo, -sq)}
	sum := dd{1, 0}
	term := dd{1, 0}
	for i := 1; i <= 12; i++ {
		term = ddMul(term, r)
		term = ddDiv(term, dd{float64(i), 0})
		sum = ddAdd(sum, term)
	}
	for i := 0; i < sq; i++ {
		sum = ddMul(sum, sum)
	}
	return dd{math.Ldexp(sum.hi, int(k)), math.Ldexp(sum.lo, int(k))}
}

// ddLog: log of a positive double as double-double (one Newton step on exp).
func ddLog(x float64) dd {
	y := dd{math.Log(x), 0}
	for i := 0; i < 2; i++ {
		e := ddExp(y)
		// y += (x - e) / e
		d := ddDiv(ddAdd(dd{x, 0}, dd{-e.hi, -e.lo}), e)
		y = ddAdd(y, d)
	}
	return y
}

func cpow(x, y float64) float64 {
	switch {
	case y == 0 || x == 1:
		return 1
	case math.IsInf(y, 0) || math.IsNaN(x) || math.IsNaN(y) || x <= 0:
		return math.Pow(x, y)
	case y == 1:
		return x
	}
	r := ddExp(ddMulF(ddLog(x), y))
	return r.hi + r.lo
}
