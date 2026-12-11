/*
876. Middle of the Linked List
Difficulty: Easy
https://leetcode.com/problems/middle-of-the-linked-list/

Given the head of a singly linked list, return the middle node of the linked list.
If there are two middle nodes, return the second middle node.
*/
package golang

type ListNode struct {
	Val  int
	Next *ListNode
}

func middleNode(head *ListNode) *ListNode {
	p1 := head
	p2 := head

	for {
		if p2 == nil || p2.Next == nil {
			break
		}
		p1 = p1.Next
		p2 = p2.Next.Next
	}

	return p1
}
