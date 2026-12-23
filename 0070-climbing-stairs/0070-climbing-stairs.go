func climbStairs(n int) int {
    odd := 1
    even := 0
    for i:=n-1; i > 0; i-- {
        c := odd
        odd = odd + even
        even = c
    }
    return odd + even
}