// https://leetcode.com/problems/logger-rate-limiter/
// N is the number of messages
// time complexity is O(1)
// space complexity is O(N)

package main

type Logger struct {
	mp map[string]int
}

func Constructor359() Logger {
	return Logger{mp: make(map[string]int)}
}

func (this *Logger) ShouldPrintMessage(timestamp int, message string) bool {
	ts := this.mp[message]
	if ts > timestamp {
		return false
	}
	this.mp[message] = timestamp + 10
	return true
}
