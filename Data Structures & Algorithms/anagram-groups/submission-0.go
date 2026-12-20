func groupAnagrams(strs []string) [][]string {
    data := make(map[[26]byte][]string)

    for _, word := range strs {
        var key [26]byte

        for i := 0; i < len(word); i++ {
            key[word[i]-'a']++
        }

        data[key] = append(data[key], word)
    }

    result := make([][]string, 0, len(data))

    for _, group := range data {
        result = append(result, group)
    }

    return result
}
