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

		for encoded[j] != '#' {
			j++
		}

		length, err := strconv.Atoi(encoded[i:j])

		if err != nil {
			panic(err)
		}

		j++
		end := j + length

		strs = append(strs, encoded[j:end])
		i = end

	}

	return strs
}
