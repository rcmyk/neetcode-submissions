/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reverseList(head *ListNode) *ListNode {
    var prevprev, prev, curr *ListNode

	curr = head

	for curr != nil {
		prevprev = prev
		prev = curr
		curr = curr.Next

		if prev != nil {
			prev.Next = prevprev
		}
	}
	
	return prev
}
