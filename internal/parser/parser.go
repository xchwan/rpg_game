package parser

import (
	"bufio"
	"io"
	"strconv"
	"strings"
)

func Parse(r io.Reader) GameConfig {
	scanner := bufio.NewScanner(r)

	var Troop1, Troop2 []UnitConfig
	var inputs []int
	var current *[]UnitConfig

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		switch {
		case strings.HasPrefix(line, "#軍隊1") && strings.HasSuffix(line, "開始"):
			current = &Troop1

		case strings.HasPrefix(line, "#軍隊2") && strings.HasSuffix(line, "開始"):
			current = &Troop2

		case strings.HasPrefix(line, "#軍隊") && strings.HasSuffix(line, "結束"):
			current = nil

		case current != nil:
			fields := strings.Fields(line)
			if len(fields) < 4 {
				continue
			}

			hp, _ := strconv.Atoi(fields[1])
			mp, _ := strconv.Atoi(fields[2])
			str, _ := strconv.Atoi(fields[3])

			unit := UnitConfig{
				Name:    fields[0],
				HP:      hp,
				MP:      mp,
				STR:     str,
				Actions: fields[4:],
			}
			*current = append(*current, unit)

		default:
			line = strings.ReplaceAll(line, ",", " ")
			fields := strings.Fields(line)

			for _, f := range fields {
				v, err := strconv.Atoi(f)
				if err != nil {
					continue
				}
				inputs = append(inputs, v)
			}
		}
	}

	return GameConfig{
		Troop1: Troop1,
		Troop2: Troop2,
		Inputs: inputs,
	}
}
