package parser

import (
	"bufio"
	"io"
	"strconv"
	"strings"
)

func Parse(r io.Reader) GameConfig {
	scanner := bufio.NewScanner(r)

	var troops []TroopConfig
	var current *TroopConfig
	var inputs []int

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		switch {
		case strings.HasPrefix(line, "#軍隊") && strings.HasSuffix(line, "開始"):
			current = &TroopConfig{}

		case strings.HasPrefix(line, "#軍隊") && strings.HasSuffix(line, "結束"):
			troops = append(troops, *current)
			current = nil

		case current != nil:
			fields := strings.Fields(line)
			unit := UnitConfig{
				Name: fields[0],
			}
			unit.HP, _ = strconv.Atoi(fields[1])
			unit.MP, _ = strconv.Atoi(fields[2])
			unit.STR, _ = strconv.Atoi(fields[3])
			unit.Skills = fields[4:]
			current.Units = append(current.Units, unit)

		default:
			// 行動輸入
			v, _ := strconv.Atoi(line)
			inputs = append(inputs, v)
		}
	}

	return GameConfig{
		Troops: troops,
		Inputs: inputs,
	}
}
