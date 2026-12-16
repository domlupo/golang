// https://leetcode.com/problems/time-based-key-value-store/
// M is the total number of keys, N is the number of data for a key
// time complexity is O(1) for set and O(log(N)) for get
// space complexity is O(M*N)

package main

type TimeVal struct {
	t int
	v string
}

type TimeMap struct {
	mp map[string][]TimeVal
}

func Constructor981() TimeMap {
	return TimeMap{mp: make(map[string][]TimeVal)}
}

func (this *TimeMap) Set(key string, value string, timestamp int) {
	tv := TimeVal{t: timestamp, v: value}
	this.mp[key] = append(this.mp[key], tv)
}

func (this *TimeMap) Get(key string, timestamp int) string {
	a := this.mp[key]
	var ans string
	l, r := 0, len(a)-1
	for l <= r {
		m := (l + r) / 2
		if a[m].t <= timestamp {
			ans = a[m].v
			l = m + 1
		} else {
			r = m - 1
		}
	}
	return ans
}
