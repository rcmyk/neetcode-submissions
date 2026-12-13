/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func rotate(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return head
	}
	// bring the last node first	
	curr := head
	prev := head
	for curr != nil && curr.Next != nil {
		prev = curr
		curr = curr.Next
	}
	prev.Next = nil
	curr.Next = head
	return curr
}

func reorderList(head *ListNode) {
	// [0, 1, 2, 3, 4, 5, 6]
	// [0, 6, 1, 2, 3, 4, 5] 
	// [0, 6, 1, 5, 2, 3, 4] 
	// [0, 6, 1, 5, 2, 4, 3] 
	curr := head
	for curr != nil {
		curr.Next = rotate(curr.Next)
		curr = curr.Next
		if curr != nil {
			curr = curr.Next
		}
	}
}