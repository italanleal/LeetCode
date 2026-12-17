func strStr(haystack string, needle string) int {
    k := 0
    var found bool

    for k <= len(haystack) - len(needle) {
        found = true
        for i, value := range needle {
            if value != rune(haystack[k+i]) {
                found = false
                break

            }
        }

        if found {
            break
        }
        k++
    }

    if found {
        return k
    } else {
        return -1
    }
}