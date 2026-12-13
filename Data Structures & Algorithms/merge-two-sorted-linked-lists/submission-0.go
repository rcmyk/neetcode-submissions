/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {
	sentinel := &ListNode{}
	curr := sentinel
	for list1 != nil && list2 != nil {
		var target *ListNode
		if list1.Val < list2.Val {
			target = list1
			list1 = list1.Next
		} else {
			target = list2
			list2 = list2.Next
		}
		target.Next = nil
		curr.Next = target
		curr = curr.Next
	}

	if list1 != nil {
		curr.Next = list1
	}
	if list2 != nil {
		curr.Next = list2
	}
	return sentinel.Next
}
