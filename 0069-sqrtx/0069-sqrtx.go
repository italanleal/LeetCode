func mySqrt(x int) int {
    q := 0

    for q*q < x {
        q +=1
    }
    
    if q*q == x {
        return q
    }

    q--

    d := float64(x - q*q)/float64(2*q)
    
    return q + int(d - 0.5)
}