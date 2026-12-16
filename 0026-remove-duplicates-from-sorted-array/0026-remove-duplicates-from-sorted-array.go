func removeDuplicates(nums []int) int {
    write := 1
    read := 1

    for read < len(nums) {
        if nums[write-1] == nums[read] {
            read++
            continue
        } 
        nums[write] = nums[read]
        read++
        write++
    }

    return write
}