func plusOne(digits []int) []int {
    for i:= len(digits)-1; i >=0; i-- {
        if digits[i] > 8 {
            digits[i] = 0
            continue 
        }
        digits[i] += 1
        break
    }

    if digits[0] == 0 {
        output := make([]int, len(digits) +1)
        output[0] = 1
        copy(output[1:], digits)

        return output
    } 
    
    return digits
}