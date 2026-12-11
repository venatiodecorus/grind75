/*
206. Reverse Linked List
Difficulty: Easy
https://leetcode.com/problems/reverse-linked-list/

Given the head of a singly linked list, reverse the list, and return the reversed list.
*/
package golang

type ListNode struct {
	Val  int
	Next *ListNode
}

func reverseList(head *ListNode) *ListNode {
	return reverse(head)
}

func reverse(node *ListNode) *ListNode {
	if node == nil || node.Next == nil {
		return node
	}
	next := reverse(node.Next)
	node.Next.Next = node
	node.Next = nil
	return next
}
