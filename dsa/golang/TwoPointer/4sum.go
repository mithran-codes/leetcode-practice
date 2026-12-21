/*

    18. 4Sum

    Given an array nums of
    n integers, return an
    array of all the unique
    quadruplets [nums[a],
    nums[b], nums[c], nums[d]]
    such that:

    0 <= a, b, c, d < n
    a, b, c, and d are distinct.
    nums[a] + nums[b] + nums[c]
    + nums[d] == target
    You may return the answer
    in any order.

    Example 1:
    Input: nums = [1,0,-1,0,-2,2],
    target = 0
    Output: [[-2,-1,1,2],[-2,0,0,2],
    [-1,0,0,1]]

    Example 2:
    Input: nums = [2,2,2,2,2], target = 8
    Output: [[2,2,2,2]]

    Constraints:
    1 <= nums.length <= 200
    -109 <= nums[i] <= 109
    -109 <= target <= 109

*/

func fourSum(nums []int, target int) [][]int {
    slices.Sort(nums)
    res := [][]int{}
    quad := []int{}

    var kSum func(k, start, target int)
    kSum = func(k, start, target int) {
        if k == 2 {
            l, r := start, len(nums) - 1

            for l < r {
                sum := nums[l] + nums[r]
                if sum < target {
                    l++
                } else if sum > target {
                    r--
                } else {
                    temp := make([]int, len(quad))
                    copy(temp, quad)
                    temp = append(temp, nums[l], nums[r])
                    res = append(res, temp)
                    l++
                    r--
                    for l < r && nums[l] == nums[l-1] {
                        l++
                    }
                    for l < r && nums[r] == nums[r+1] {
                        r--
                    }
                }
            }
            return
        }

        for i := start; i <= len(nums) - k; i++ {
            if i > start && nums[i] == nums[i-1] {
                continue
            }
            quad = append(quad, nums[i])
            kSum(k-1, i+1, target-nums[i])
            quad = quad[:len(quad)-1]
        }
    }

    kSum(4, 0, target)
    return res
}

