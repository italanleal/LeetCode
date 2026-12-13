func romanToInt(s string) int {
    symbols := make(map[string]int, 7)
    symbols["I"] = 1
    symbols["V"] = 5
    symbols["X"] = 10
    symbols["L"] = 50
    symbols["C"] = 100
    symbols["D"] = 500
    symbols["M"] = 1000

    sum := 0
    i := len(s) - 1
    lastValue := symbols[string(s[i])]
    i--
    for i >= 0 {
        currentValue := symbols[string(s[i])]
        i--
        if currentValue >= lastValue {
            sum += lastValue
            lastValue = currentValue
        } else {
            lastValue = (lastValue - currentValue)
        }
    }
    sum += lastValue
    return sum
}

