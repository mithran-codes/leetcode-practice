/*

    912. Sort an Array

    Given an array of
    integers nums, sort
    the array in ascending
    order and return it.

    You must solve the problem
    without using any built-in
    functions in O(nlog(n))
    time complexity and with
    the smallest space complexity
    possible.

    Example 1:
    Input: nums = [5,2,3,1]
    Output: [1,2,3,5]
    Explanation: After sorting
    the array, the positions of
    some numbers are not changed
    (for example, 2 and 3), while
    the positions of other numbers
    are changed (for example, 1 and 5).

    Example 2:
    Input: nums = [5,1,1,2,0,0]
    Output: [0,0,1,1,2,5]
    Explanation: Note that the
    values of nums are not necessarily
    unique.

    Constraints:
    1 <= nums.length <= 5 * 104
    -5 * 104 <= nums[i] <= 5 * 104

*/

// Counting sort
func sortArray(nums []int) []int {
    freqCount := map[int]int{}
    minVal, maxVal := math.MaxInt, math.MinInt
    for _, n := range nums {
        freqCount[n]++
        minVal = min(minVal, n)
        maxVal = max(maxVal, n)
    }

    idx := 0
    for val := minVal; val <= maxVal; val++ {
        for freqCount[val] > 0 {
            nums[idx] = val
            idx++
            freqCount[val]--
        }
        
    }

    return nums
}

// Merge sort
func sortArray(nums []int) []int {
    if len(nums) < 2 {
        return nums
    }
    left := sortArray(nums[:len(nums)/2])
    right := sortArray(nums[len(nums)/2:])
    return merge(left, right)
}

func merge(a, b []int) []int {
    final := []int{}
    i, j := 0, 0

    for i < len(a) && j < len(b) {
        if a[i] < b[j] {
            final = append(final, a[i])
            i++
        } else {
            final = append(final, b[j])
            j++
        }
    }
    for ;i < len(a); i++ {
        final = append(final, a[i])
    }
    for ;j < len(b); j++ {
        final = append(final, b[j])
    }
    return final
}

