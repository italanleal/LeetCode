func climbStairs(n int) int {
    odd := 1
    even := 0
    for i:=n-1; i > 0; i-- {
        odd = odd + even
        even = odd - even
    }
    return odd + even
}