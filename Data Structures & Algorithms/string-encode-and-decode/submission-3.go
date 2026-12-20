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
strs := make([]string, 0)

	for i := 0; i < len(encoded); {
		j := i

		for ; encoded[j] != '#' && j < len(encoded); j++ {
		}

		length, err := strconv.Atoi(encoded[i:j])

		if err != nil {
			panic(err)
		}

		end := j + length + 1

		strs = append(strs, encoded[j+1:end])
		i = end

	}

	return strs
}
