func convert(s string, numRows int) string {
    if len(s) <= numRows || numRows <= 1 {
        return s
    }

    cycle := 2*numRows - 2
    cols := ((len(s) + cycle - 1) / cycle) * (numRows - 1)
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

    return string(output[:n])
}