func lengthOfLastWord(s string) int {
    k:=0
    i:=len(s) -1

    for i >= 0 {
        if string(s[i]) == " " {
           i--
        } else {
            break
        }
    }

    for i >= 0 {
        if string(s[i]) == " " {
            break
        }
        i--
        k++
    }

    return k
}