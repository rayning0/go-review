package main

import "fmt"

func newRateLimiter(maxRequests int) func() bool {
	count := 0

	return func() bool {
		if count >= maxRequests {
			return false
		}
		count++
		return true
	}
}

func main() {
	userA := newRateLimiter(2)
	userB := newRateLimiter(1)

	// After running newRateLimiter(), userA now holds that inner anonymous function, not newRateLimiter.
	// When you run fmt.Println(userA()), Go evaluates userA() first, which jumps into the inner function. This increments counter.
	fmt.Println(userA()) // true  (1 of 2)
	fmt.Println(userA()) // true  (2 of 2)
	fmt.Println(userA()) // false (limit exceeded)

	fmt.Println(userB()) // true  (1 of 1)
	fmt.Println(userB()) // false (limit exceeded)
}
