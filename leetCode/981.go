// https://leetcode.com/problems/time-based-key-value-store/
// M is the total number of keys, N is the number of data for a key
// time complexity is O(1) for set and O(log(N)) for get
// space complexity is O(M*N)

package main

type record struct {
	t int
	v string
}

type TimeMap struct {
	mp map[string][]record
}

func Constructor981() TimeMap {
	return TimeMap{mp: make(map[string][]record)}
}

func (this *TimeMap) Set(key string, value string, timestamp int) {
	r := record{v: value, t: timestamp}
	this.mp[key] = append(this.mp[key], r)
}

func (this *TimeMap) Get(key string, timestamp int) string {
	records := this.mp[key]
	l, r := 0, len(records)-1
	var ans string
	for l <= r {
		m := (l + r) / 2
		if records[m].t <= timestamp {
			ans = records[m].v
			l = m + 1
		} else {
			r = m - 1
		}
	}
	return ans
}
