package triangles

import (
	"fmt"
	"strings"
)

// Erwartet eine Seitenlänge `length`.
// Zeichnet ein gleichschenkliges, rechtwinkliges Dreieck mit diesen Seitenlängen auf der Konsole.
// Der rechte Winkel soll links unten liegen und die Seiten sollen
// vertikal bzw. horizontal verlaufen.
// Die Zeichen für Rand und Füllung des Rechtecks werden als Parameter erwartet.
func DrawTriangle(length int, inner, outer string) {
	for w := 1; w <= length; w++ {
		if w <= 2 || w == length {
			fmt.Println(strings.Repeat(outer, w))
		} else {
			fmt.Println(outer + strings.Repeat(inner, w-2) + outer)
		}
	}
}
