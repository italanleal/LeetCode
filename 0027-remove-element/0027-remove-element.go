func removeElement(nums []int, val int) int {
    read := 0
    write := 0

    for read < len(nums) {
        if nums[read] == val {
            read++
            continue
        }
        nums[write] = nums[read]
        read++
        write++
    }
    
    return write
}