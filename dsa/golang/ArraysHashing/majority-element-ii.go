/*

    229. Majority Element II

    Given an integer array of
    size n, find all elements
    that appear more than ⌊n / 3⌋
    times.

    Example 1:
    Input: nums = [3,2,3]
    Output: [3]

    Example 2:
    Input: nums = [1]
    Output: [1]

    Example 3:
    Input: nums = [1,2]
    Output: [1,2]

    Constraints:
    1 <= nums.length <= 5 * 104
    -109 <= nums[i] <= 109

    Follow up: Could you solve
    the problem in linear time
    and in O(1) space?

*/


func majorityElement(nums []int) []int {
    count := map[int]int{}

    for _, n := range nums {
        count[n]++
        if len(count) >= 3 {
            for k := range count {
                count[k]--
                if count[k] == 0 {
                    delete(count, k)
                }
            }
        }
    }

    for k := range count {
        count[k] = 0
    }

    for _, n := range nums {
        if _, exists := count[n]; exists {
            count[n]++
        }
    }

    res := []int{}
    for k, v := range count {
        if v > len(nums) / 3 {
            res = append(res, k)
        }
        
    }

    return res
}

