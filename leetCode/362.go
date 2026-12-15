// https://leetcode.com/problems/design-hit-counter/
// N is the length of nums
// time complexity is O(1)
// space complexity is O(1)

package main

type HitCounter struct {
	times, counts [300]int
}

func Constructor362() HitCounter {
	return HitCounter{}
}

func (this *HitCounter) Hit(timestamp int) {
	i := timestamp % 300
	if this.times[i] != timestamp {
		this.times[i] = timestamp
		this.counts[i] = 0
	}
	this.counts[i]++
}

func (this *HitCounter) GetHits(timestamp int) int {
	var hits int
	for i, t := range this.times {
		if t > timestamp-300 {
			hits += this.counts[i]
		}
	}
	return hits
}
