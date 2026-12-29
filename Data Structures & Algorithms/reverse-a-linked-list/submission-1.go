func reverseList(head *ListNode) *ListNode {
	var current *ListNode
	for head != nil {
		current, head, head.Next = head, head.Next, current
	}
	return current
}