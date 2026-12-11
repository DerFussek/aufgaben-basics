package rectangles

import "fmt"

// Erwartet zwei Seitenlängen `height` und `width`.
// Zeichnet ein Rechteck mit diesen Seitenlängen auf der Konsole.
// Die Zeichen für Rand und Füllung des Rechtecks werden als Parameter erwartet.
func DrawRectangle(height, width int, inner, outer string) {
	for range width {
		fmt.Print(outer)
	}
	fmt.Println("")

	for range height - 2 {
		fmt.Print(outer)
		for range width - 2 {
			fmt.Print(inner)
		}
		fmt.Println(outer)
	}

	for range width {
		fmt.Print(outer)
	}
	fmt.Println("")
}

// REMARKS
// - Wenn Sie diese Aufgabe gelöst haben, können Sie die Aufgaben
//   für das Zeichnen von leeren und gefüllten Rechtecken sehr viel einfacher lösen.
