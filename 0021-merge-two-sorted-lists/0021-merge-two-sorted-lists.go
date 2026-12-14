/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {
    var head *ListNode
    var current *ListNode

    if list1 == nil {
        return list2
    }

    if list2 == nil {
        return list1
    }

    if(list1.Val <= list2.Val){
        head = list1
        list1 = list1.Next
    } else {
        head = list2
        list2 = list2.Next
    }
    current = head

    for list1 != nil && list2 != nil {
        if list1.Val <= list2.Val {
            current.Next = list1
            list1 = list1.Next
        } else {
            current.Next = list2
            list2 = list2.Next
        }
        current = current.Next
    }
    var tail *ListNode

    if list1 == nil {
        tail = list2
    } else {
        tail = list1
    }

    current.Next = tail

    return head
}