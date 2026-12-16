// https://leetcode.com/problems/snapshot-array/
// time complexity for set and snap is O(1)
// time complexity for get an index with K records is O(log(K))
// space complexity is O(length + number of set calls)

package main

type record struct {
	id, val int
}

type SnapshotArray struct {
	records [][]record
	id      int
}

func Constructor1146(length int) SnapshotArray {
	return SnapshotArray{records: make([][]record, length)}
}

func (this *SnapshotArray) Set(index int, val int) {
	this.records[index] = append(this.records[index], record{id: this.id, val: val})
}

func (this *SnapshotArray) Snap() int {
	this.id++
	return this.id - 1
}

func (this *SnapshotArray) Get(index int, snap_id int) int {
	var ans int
	records := this.records[index]
	l, r := 0, len(records)-1
	for l <= r {
		m := (l + r) / 2
		if records[m].id <= snap_id {
			ans = records[m].val
			l = m + 1
		} else {
			r = m - 1
		}
	}
	return ans
}
