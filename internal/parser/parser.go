package parser

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func Parse(r io.Reader) (GameConfig, error) {
	scanner := bufio.NewScanner(r)

	var Troop1, Troop2 []UnitConfig
	var inputs []int
	var current *[]UnitConfig
	lineNo := 0

	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		switch {
		case strings.HasPrefix(line, "#軍隊-1-開始"):
			current = &Troop1

		case strings.HasPrefix(line, "#軍隊-2-開始"):
			current = &Troop2

		case strings.HasPrefix(line, "#軍隊") && strings.HasSuffix(line, "結束"):
			current = nil

		case current != nil:
			fields := strings.Fields(line)
			if len(fields) < 4 {
				return GameConfig{}, fmt.Errorf("line %d: invalid unit definition %q", lineNo, line)
			}

			hp, err := strconv.Atoi(fields[1])
			if err != nil {
				return GameConfig{}, fmt.Errorf("line %d: invalid HP %q", lineNo, fields[1])
			}
			mp, err := strconv.Atoi(fields[2])
			if err != nil {
				return GameConfig{}, fmt.Errorf("line %d: invalid MP %q", lineNo, fields[2])
			}
			str, err := strconv.Atoi(fields[3])
			if err != nil {
				return GameConfig{}, fmt.Errorf("line %d: invalid STR %q", lineNo, fields[3])
			}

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
					return GameConfig{}, fmt.Errorf("line %d: invalid input token %q", lineNo, f)
				}
				inputs = append(inputs, v)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return GameConfig{}, fmt.Errorf("scan failed: %w", err)
	}

	return GameConfig{
		Troop1: Troop1,
		Troop2: Troop2,
		Inputs: inputs,
	}, nil
}
