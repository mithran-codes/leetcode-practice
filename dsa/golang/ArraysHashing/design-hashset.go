/*

    705. Design HashSet

    Design a HashSet without
    using any built-in hash
    table libraries.

    Implement MyHashSet class:

    void add(key) Inserts the
    value key into the HashSet.
    bool contains(key) Returns
    whether the value key exists
    in the HashSet or not.
    void remove(key) Removes the
    value key in the HashSet. If
    key does not exist in the
    HashSet, do nothing.

    Example 1:
    Input
    ["MyHashSet", "add", "add", "contains",
    "contains", "add", "contains", "remove",
    "contains"]
    [[], [1], [2], [1], [3], [2], [2], [2], [2]]
    Output
    [null, null, null, true, false,
    null, true, null, false]

    Explanation
    MyHashSet myHashSet = new MyHashSet();
    myHashSet.add(1);      // set = [1]
    myHashSet.add(2);      // set = [1, 2]
    myHashSet.contains(1); // return True
    myHashSet.contains(3); // return False,
    // (not found)
    myHashSet.add(2);      // set = [1, 2]
    myHashSet.contains(2); // return True
    myHashSet.remove(2);   // set = [1]
    myHashSet.contains(2); // return False,
    // (already removed)
    

    Constraints:
    0 <= key <= 106
    At most 104 calls will be made to add,
    remove, and contains.

*/

type SLLNode struct {
    key int
    next *SLLNode
}


type MyHashSet struct {
    set []SLLNode
}


func Constructor() MyHashSet {
    set := make([]SLLNode, 10000)
    return MyHashSet {
        set: set,
    }
}


func (this *MyHashSet) Add(key int)  {
    slot := key % 10000
    prev, cur := &this.set[slot], this.set[slot].next
    for cur != (*SLLNode)(nil) {
        if cur.key == key {
            return
        }
        prev, cur = cur, cur.next
    }
    prev.next = &SLLNode{key: key}
}


func (this *MyHashSet) Remove(key int)  {
    slot := key % 10000
    prev, cur := &this.set[slot], this.set[slot].next
    for cur != (*SLLNode)(nil) {
        if cur.key == key {
            prev.next = cur.next
            return
        }
        prev, cur = cur, cur.next
    }
}


func (this *MyHashSet) Contains(key int) bool {
    slot := key % 10000
    cur := this.set[slot].next
    for cur != (*SLLNode)(nil) {
        if cur.key == key {
            return true
        }
        cur = cur.next
    }
    return false
}


/**
 * Your MyHashSet object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Add(key);
 * obj.Remove(key);
 * param_3 := obj.Contains(key);
 */

