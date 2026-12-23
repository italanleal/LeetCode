func climbStairs(n int) int {
    odd := 1
    even := 0
    for i:=2; i <= n; i++ {
        if i%2 == 0 {
            c := odd
            odd = odd + even
            even = c
        } else {
            c := odd
            odd = odd + even
            even = c
        }
    }
    return odd + even
}