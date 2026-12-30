package diff

import (
	"math"
	"sort"
)

func Percentile(vals []float64, p float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	cp := append([]float64(nil), vals...)
	sort.Float64s(cp)
	if p <= 0 {
		return cp[0]
	}
	if p >= 100 {
		return cp[len(cp)-1]
	}
	rank := p / 100 * float64(len(cp)-1)
	lo := int(math.Floor(rank))
	hi := int(math.Ceil(rank))
	if lo == hi {
		return cp[lo]
	}
	frac := rank - float64(lo)
	return cp[lo]*(1-frac) + cp[hi]*frac
}

// MannWhitneyU computes the two-sided Mann-Whitney U test p-value with tie correction
// and continuity correction (normal approximation).
func MannWhitneyU(a, b []float64) (u float64, p float64) {
	n1, n2 := len(a), len(b)
	if n1 == 0 || n2 == 0 {
		return 0, 1
	}
	type item struct {
		v  float64
		gr int
	}
	all := make([]item, 0, n1+n2)
	for _, v := range a {
		all = append(all, item{v, 0})
	}
	for _, v := range b {
		all = append(all, item{v, 1})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].v < all[j].v })
	ranks := make([]float64, len(all))
	tieSum := 0.0
	for i := 0; i < len(all); {
		j := i + 1
		for j < len(all) && all[j].v == all[i].v {
			j++
		}
		avg := float64(i+j-1)/2.0 + 1.0
		for k := i; k < j; k++ {
			ranks[k] = avg
		}
		t := float64(j - i)
		if t > 1 {
			tieSum += t*t*t - t
		}
		i = j
	}
	r1 := 0.0
	for i, it := range all {
		if it.gr == 0 {
			r1 += ranks[i]
		}
	}
	u1 := r1 - float64(n1*(n1+1))/2.0
	u2 := float64(n1*n2) - u1
	u = math.Min(u1, u2)
	n := float64(n1 + n2)
	mean := float64(n1*n2) / 2.0
	variance := float64(n1*n2) / 12.0 * ((n + 1) - tieSum/(n*(n-1)))
	if variance <= 0 {
		return u, 1
	}
	z := (math.Abs(u-mean) - 0.5) / math.Sqrt(variance)
	if z < 0 {
		z = 0
	}
	p = math.Erfc(z / math.Sqrt2)
	if p > 1 {
		p = 1
	}
	if p < 0 {
		p = 0
	}
	return u, p
}

func median(vals []float64) float64 { return Percentile(vals, 50) }

func roundTo(v float64, places int) float64 {
	pow := math.Pow(10, float64(places))
	return math.Round(v*pow) / pow
}
