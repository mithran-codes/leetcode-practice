/*

    307. Range Sum Query - Mutable

    Given an integer array nums,
    handle multiple queries of the
    following types:

    Update the value of an element
    in nums. Calculate the sum of
    the elements of nums between
    indices left and right inclusive
    where left <= right.
    Implement the NumArray class:

    NumArray(int[] nums) Initializes
    the object with the integer array nums.
    void update(int index, int val)
    Updates the value of nums[index] to be val.
    int sumRange(int left, int right)
    Returns the sum of the elements of
    nums between indices left and right
    inclusive (i.e. nums[left] +
    nums[left + 1] + ... + nums[right]).

    Example 1:
    Input
    ["NumArray", "sumRange", "update", "sumRange"]
    [[[1, 3, 5]], [0, 2], [1, 2], [0, 2]]
    Output
    [null, 9, null, 8]

    Explanation
    NumArray numArray = new NumArray([1, 3, 5]);
    numArray.sumRange(0, 2); // return 1 + 3 + 5 = 9
    numArray.update(1, 2);   // nums = [1, 2, 5]
    numArray.sumRange(0, 2); // return 1 + 2 + 5 = 8

    Constraints:
    1 <= nums.length <= 3 * 104
    -100 <= nums[i] <= 100
    0 <= index < nums.length
    -100 <= val <= 100
    0 <= left <= right < nums.length
    At most 3 * 104 calls will be made to update
    and sumRange.

*/

type NumArray struct {
    prefixSum []int
}


func Constructor(nums []int) NumArray {
    ps := make([]int, len(nums))
    sum := 0
    for i, n := range nums {
        sum += n
        ps[i] = sum
    }
    return NumArray {
        prefixSum: ps,
    }
}


func (this *NumArray) Update(index int, val int)  {
    old := this.prefixSum[index]
    if index > 0 {
        old -= this.prefixSum[index-1]
    }

    diff := val - old
    for i := index; i < len(this.prefixSum); i++ {
        this.prefixSum[i] += diff
    }
}


func (this *NumArray) SumRange(left int, right int) int {
    ans := this.prefixSum[right]
    if (left - 1) > -1 {
        ans -= this.prefixSum[left-1]
    }
    return ans
}


/**
 * Your NumArray object will be instantiated and called as such:
 * obj := Constructor(nums);
 * obj.Update(index,val);
 * param_2 := obj.SumRange(left,right);
 */
