func merge(nums1 []int, m int, nums2 []int, n int)  {
    res := make([]int, m+n, m+n)

    km:= 0
    kn:= 0

    for km < m && kn < n {
        if nums1[km] <= nums2[kn] {
            res[km+kn] = nums1[km]
            km++
        } else {
            res[km+kn] = nums2[kn]
            kn++
        }
    }

    for km < m {
        res[km+kn] = nums1[km]
        km++
    }

    for kn < n {
        res[km+kn] = nums2[kn]
        kn++
    }

    copy(nums1, res)
}