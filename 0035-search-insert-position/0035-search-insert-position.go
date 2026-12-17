func searchInsert(nums []int, target int) int {
    k := 0

    for k < len(nums) {
        if target > nums[k] {
            k++ 
            continue
        }
       break
    }
    
    return k
}