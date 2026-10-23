/*

	23. Merge k Sorted Lists

	You are given an array of k
	linked-lists lists, each
	linked-list is sorted in
	ascending order.

	Merge all the linked-lists into
	one sorted linked-list and return it.

	Example 1:
	Input: lists = [[1,4,5],[1,3,4],
	[2,6]]
	Output: [1,1,2,3,4,4,5,6]
	Explanation: The linked-lists
	are:
	[
	1->4->5,
	1->3->4,
	2->6
	]
	merging them into one sorted
	linked list:
	1->1->2->3->4->4->5->6

	Example 2:
	Input: lists = []
	Output: []

	Example 3:
	Input: lists = [[]]
	Output: []
	

	Constraints:
	k == lists.length
	0 <= k <= 104
	0 <= lists[i].length <= 500
	-104 <= lists[i][j] <= 104
	lists[i] is sorted in ascending order.
	The sum of lists[i].length will not
	exceed 104.

*/

// TC: O(n*k)

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */


func mergeKLists(lists []*ListNode) *ListNode {
    dummy := &ListNode{}
    cur := dummy

    for {

        lowIdx := -1
        for i := 0; i < len(lists); i++ {
            if lists[i] == nil {
                continue
            }
            if lowIdx == -1 || lists[i].Val < lists[lowIdx].Val {
                lowIdx = i
            }
        }

        if lowIdx == -1 {
            break
        }
        cur.Next = lists[lowIdx]
        lists[lowIdx] = lists[lowIdx].Next
        cur = cur.Next
    }

    return dummy.Next
}


// TC: O(nlogk)

type MinHeap []*ListNode

func (mh MinHeap) Len() int { return len(mh) }
func (mh MinHeap) Less(i, j int) bool { return mh[i].Val < mh[j].Val }
func (mh MinHeap) Swap(i, j int) { mh[i], mh[j] = mh[j], mh[i] }
func (mh *MinHeap) Push(x any) {
    *mh = append(*mh, x.(*ListNode))
}
func (mh *MinHeap) Pop() any {
    x := (*mh)[len(*mh)-1]
    (*mh) = (*mh)[:len(*mh)-1]
    return x
}

func mergeKLists(lists []*ListNode) *ListNode {

    mh := &MinHeap{}
    for i := 0; i < len(lists); i++ {
        if lists[i] != nil {
            heap.Push(mh, lists[i])
        }
    }

    dummy := &ListNode{}
    cur := dummy

    for mh.Len() > 0 {

        cur.Next = heap.Pop(mh).(*ListNode)
        cur = cur.Next

        if cur.Next != nil {
            heap.Push(mh, cur.Next)
        }

    }

    return dummy.Next
}


// Merge Sort | Divide & conquer. TC: O(nlogk) ; SC: O(logk)

func mergeKLists(lists []*ListNode) *ListNode {
    return divide(lists, 0, len(lists) - 1)
}

func divide(lists []*ListNode, l, r int) *ListNode {
    if l > r {
        return nil
    }
    if l == r {
        return lists[l]
    }

    mid := l + (r -l) / 2
    l1 := divide(lists, l, mid)
    l2 := divide(lists, mid + 1, r)

    return conquer(l1, l2)
}

func conquer(l1, l2 *ListNode) *ListNode {
    dummy := &ListNode{}
    cur := dummy

    for l1 != nil && l2 != nil {
        if l1.Val < l2.Val {
            cur.Next = l1
            l1 = l1.Next
        } else {
            cur.Next = l2
            l2 = l2.Next
        }
        cur = cur.Next
    }

    if l1 != nil {
        cur.Next = l1
    }
    if l2 != nil {
        cur.Next = l2
    }

    return dummy.Next
}


