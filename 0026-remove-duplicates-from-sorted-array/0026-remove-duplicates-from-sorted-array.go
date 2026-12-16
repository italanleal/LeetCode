func removeDuplicates(nums []int) int {
    write := 1
    read := 1

    for read < len(nums) {
        a := nums[write-1]
        b := nums[read] 
        if a == b {
            read++
            continue
        } 
        nums[write] = nums[read]
        read++
        write++
    }

    return write
}