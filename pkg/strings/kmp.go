package strings

func Index(haystack string, needle string) int {
	var next = make([]int, len(needle))
	var j = 0
	for i := 1; i < len(needle); i++ {
		for j > 0 && needle[i] != needle[j] {
			j = next[j-1]
		}
		if needle[i] == needle[j] {
			j++
		}
		next[i] = j
	}

	var i = 0
	j = 0
	for ; i < len(haystack) && j < len(needle); i++ {
		for j > 0 && haystack[i] != needle[j] {
			j = next[j-1]
		}
		if haystack[i] == needle[j] {
			j++
		}
	}
	if j == len(needle) {
		return i - len(needle)
	}
	return -1
}

func Index2(haystack string, needle string) int {
	if len(needle) == 0 {
		return 0
	}
	var m = len(needle)
	needle = needle + "#" + haystack
	var next = make([]int, len(needle))
	var j = 0
	for i := 1; i < len(needle); i++ {
		for j > 0 && needle[i] != needle[j] {
			j = next[j-1]
		}
		if needle[i] == needle[j] {
			j++
		}
		next[i] = j
		if j == m {
			return i - 2*m
		}
	}
	return -1
}
