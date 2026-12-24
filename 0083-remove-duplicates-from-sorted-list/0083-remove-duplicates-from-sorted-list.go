/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func deleteDuplicates(head *ListNode) *ListNode {
    if head == nil {
        return head
    }
    prev := head
    for prev.Next != nil {
        curr := prev.Next
        if prev.Val == curr.Val {
            prev.Next = curr.Next
        } else {
            prev = curr
        }
    }


    return head
}