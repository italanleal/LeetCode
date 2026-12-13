func longestCommonPrefix(strs []string) string {
    i := 0
    prefix := ""

    maxI := 200
    wordRef := ""
    for _, s := range strs {
        if len(s) < maxI {
            maxI = len(s)
            wordRef = s
        } 
    }

    for i < maxI {
        missmatch := false
        target := wordRef[i]
        for _, s := range strs {
            if s[i] != target {
                missmatch = true
                break
            }
        }
        if missmatch == true {
            break
        } else {
            prefix = prefix + string(target)
            i++
        }
    }

    return prefix
}
