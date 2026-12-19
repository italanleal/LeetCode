func longestPalindrome(s string) string {
    

    for window := len(s)-1; window >= 0;  window--{
        WindowLoop:
            for i:=0; i+window < len(s); i++ {
                for j:=0; j <= window; j++ {
                    if s[i+j] != s[i+window-j] {
                        continue WindowLoop
                    }
                }
                return s[i:i+window+1]
            }
       
    }
    return s
}