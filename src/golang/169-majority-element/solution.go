/*
169. Majority Element
Difficulty: Easy
https://leetcode.com/problems/majority-element/

Given an array nums of size n, return the majority element.
The majority element is the element that appears more than floor(n / 2) times.
You may assume that the majority element always exists in the array.
*/
package golang

func majorityElement(nums []int) int {
	candidate := nums[0]
	count := 0

	for _, n := range nums {
		if n == candidate {
			count++
		} else {
			count--
		}

		if count < 0 {
			candidate = n
			count = 0
		}
	}

	return candidate
}
