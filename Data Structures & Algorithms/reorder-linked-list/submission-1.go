/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */


func reorderList(head *ListNode) {
	slow, fast := head, head
	for fast.Next != nil && fast.Next.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}

	mid := slow.Next // starting the 2nd half
	slow.Next = nil

	// Reverse the 2nd half

	var prev *ListNode
	for mid != nil {
		next := mid.Next
		mid.Next = prev
		prev = mid
		mid = next
	}

	// Merge both of them in alternating order
	first, second := head, prev
	for  second != nil {
		next1, next2 := first.Next, second.Next
		first.Next = second
		second.Next = next1
		first, second = next1, next2
	}
}