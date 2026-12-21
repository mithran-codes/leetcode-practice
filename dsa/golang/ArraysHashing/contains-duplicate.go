/*

    Given an integer array nums,
    return true if any value appears
    at least twice in the array, and
    return false if every element is
    distinct.

    Example 1:
    Input: nums = [1,2,3,1]
    Output: true

    Example 2:
    Input: nums = [1,2,3,4]
    Output: false

    Example 3:
    Input: nums = [1,1,1,3,3,4,3,2,4,2]
    Output: true

    Constraints:
    1 <= nums.length <= 105
    -109 <= nums[i] <= 109

*/

package main

import "fmt"

// func containsDuplicate(nums []int) bool {
// 	var count = make(map[int]bool)
// 	for _, i := range nums {
// 		_, ok := count[i]
// 		if ok {
// 			return true
// 		} else {
// 			count[i] = true
// 		}
// 	}
// 	return false
// }


func containsDuplicate(nums []int) bool {
    contains := make(map[int]struct{}) // empty struct takes no space

    for _, n := range(nums) {
        if _, exists := contains[n]; exists {
            return true
        }
        contains[n] = struct{}{}
    }

    return false
}


func main() {
	fmt.Println(containsDuplicate([]int{1, 2, 3, 1}))
}
