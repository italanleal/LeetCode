func convert(s string, numRows int) string {
    if len(s) <= numRows || len(s) <= 1 || numRows <= 1 {
        return s
    }

    cols := ((len(s) + numRows-1)/numRows)*(numRows-1)
    rows := numRows
    output := make([]byte, cols*rows)
    i := 0
    j := 0
    dawnwards := true
    
    for a:=0; a < len(s); a++ {
        b := cols * i + j
        output[b] = s[a]

        if i == rows-1 {
            dawnwards = false
        } else if i == 0 {
            dawnwards = true
        }

        if !dawnwards {
            j++
            i--
        } else {
            i++
        }
    }
    
    n := 0
    for _, x := range output {
        if x != 0 {
            output[n] = x
            n++
        }
    }

    clear(output[n:])
    output = output[:n]
    return string(output)
}