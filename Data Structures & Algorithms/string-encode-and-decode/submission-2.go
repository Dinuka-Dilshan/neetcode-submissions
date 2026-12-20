type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	var builder strings.Builder

	for _, str := range strs {
		builder.WriteString((strconv.Itoa(len(str))))
		builder.WriteString("#")
		builder.WriteString(str)
	}

	return builder.String()

}

func (s *Solution) Decode(encoded string) []string {
	if len(encoded) == 0 {
		return []string{}
	}

	strs := make([]string, 0)
	start := 0
	end := 0

	for i := 0; i < len(encoded); i++ {
		//find next divider
		if i > end && encoded[i] == '#' {
			length, err := strconv.Atoi(encoded[end:i])

			if err != nil {
				panic("error")
			}

			end = length + i + 1
			start = i + 1
		}

		//when reach divider
		if i == end && i != 0 {
			strs = append(strs, encoded[start:end])
		}

	}

	strs = append(strs, encoded[start:end])

	return strs
}
