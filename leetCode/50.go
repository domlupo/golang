// https://leetcode.com/problems/powx-n/
// n is passed n parameter
// time complexity is O(log(n))
// space complexity is O(1)

package main

func myPow(x float64, n int) float64 {
	var negative bool
	if n < 0 {
		negative = true
		n *= -1
	}

	product := 1.0
	for n > 0 {
		mult := x
		exp := 1
		for exp*2 < n {
			mult *= mult
			exp *= 2
		}
		product *= mult
		n -= exp
	}

	if negative {
		return 1.0 / product
	} else {
		return product
	}
}
