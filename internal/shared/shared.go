package shared

import (
	"fmt"
	"github.com/xchwan/rpg_game/internal/action"
	"io"
)

func PrintTargets(out io.Writer, Actors []action.Actor) {
	for i, a := range Actors {
		if i > 0 {
			fmt.Fprint(out, " ")
		}
		fmt.Fprintf(out, "(%d) [%d]%s", i, a.GetTroopID(), a.GetName())
	}
}

func PrintActions(out io.Writer, Actor action.Actor) {
	for i, a := range Actor.GetActions() {
		if i > 0 {
			fmt.Fprint(out, " ")
		}
		fmt.Fprintf(out, "(%d) [%d]%s", i, Actor.GetTroopID(), a.Type.String())
	}
}
