func isValid(s string) bool {
    colapse := make(map[string]string)
    var stack []string

    colapse[")"] = "("
    colapse["]"] = "["
    colapse["}"] = "{"

    valid := true
    for i:=0; i < len(s); i++ {
        c := string(s[i])
        expected := colapse[c]
        if expected != "" {
            if len(stack) == 0 {
               valid = false
               break
            }
            if stack[len(stack)-1] != expected {
                valid = false
                break
            } else {
                stack = stack[:len(stack)-1]
                continue
            }
        } else {
            stack = append(stack, c)  
        }  
    }
    if len(stack) != 0 {
        valid = false
    }
    return valid
}