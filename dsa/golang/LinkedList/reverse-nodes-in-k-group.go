/*

    25. Reverse Nodes in k-Group

    Given the head of a linked list,
    reverse the nodes of the list k
    at a time, and return the modified
    list.

    k is a positive integer and is less
    than or equal to the length of the
    linked list. If the number of nodes
    is not a multiple of k then left-out
    nodes, in the end, should remain as it
    is.

    You may not alter the values in the
    list's nodes, only nodes themselves
    may be changed.

    Example 1:
    Input: head = [1,2,3,4,5], k = 2
    Output: [2,1,4,3,5]

    Example 2:
    Input: head = [1,2,3,4,5], k = 3
    Output: [3,2,1,4,5]

    Constraints:
    The number of nodes in the list
    is n.
    1 <= k <= n <= 5000
    0 <= Node.val <= 1000
    

    Follow-up: Can you solve the problem
    in O(1) extra memory space?

*/

// TC: O(n*k)


/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reverseKGroup(head *ListNode, k int) *ListNode {
    dummy := &ListNode{Next: head}
    beforeGroup := dummy

    for {
        groupEnd := nodeAfterK(beforeGroup, k)
        if groupEnd == nil {
            break
        }

        groupStart := beforeGroup.Next
        afterGroup := groupEnd.Next

        cur, prev := beforeGroup.Next, afterGroup
        for cur != afterGroup {
            tmp := cur.Next
            cur.Next = prev
            prev = cur
            cur = tmp
        }

        beforeGroup.Next = groupEnd
        beforeGroup = groupStart
    }

    return dummy.Next
}

func nodeAfterK(node *ListNode, k int) *ListNode {
    for node != nil && k > 0 {
        node = node.Next
        k--
    }
    return node
}

