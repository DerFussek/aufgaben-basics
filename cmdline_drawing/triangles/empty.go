package triangles

import (
	"fmt"
	"strings"
)

// Erwartet eine Seitenlänge `length`.
// Zeichnet ein gleichschenkliges, rechtwinkliges Dreieck mit diesen Seitenlängen auf der Konsole.
// Das Dreieck soll komplett mit `#`-Zeichen gefüllt sein.
// Der rechte Winkel soll links unten liegen und die Seiten sollen
// vertikal bzw. horizontal verlaufen.
// Der Rand des Dreiecks soll aus `#`-Zeichen bestehen, der Innenraum soll leer sein.
func DrawEmptyTriangle(length int) {
	for w := 1; w < length; w++ {
		fmt.Println(DrawEmptyLinie(w))
	}

	// Die unterste Zeile ist die Grundseite und komplett gefüllt.
	if length > 0 {
		fmt.Println(strings.Repeat("#", length))
	}
}

func DrawEmptyLinie(length int) string {
	if length == 0 {
		return ""
	}

	if length == 1 {
		return "#"
	}

	if length == 2 {
		return "##"
	}

	res := "#"
	for range length - 2 {
		res += " "
	}
	res += "#"

	return res

}
