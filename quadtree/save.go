package quadtree

import (
	"os"
	"fmt"
)

// QuadtreeToArray convertit un quadtree en un tableau 2D.
func QuadtreeToArray(qt *Quadtree) [][]int {
	array := make([][]int, qt.Height)
	for y := range array {
		array[y] = make([]int, qt.Width)
		for x := range array[y] {
			array[y][x] = qt.GetTile(x, y)
		}
	}
	return array
}

// SaveArrayToFile sauvegarde un tableau 2D dans un fichier.
func SaveArrayToFile(array [][]int, filename string) error {
	file, err := os.Create(filename)
	if (err != nil) {
		return err
	}
	defer file.Close()

	for _, row := range array {
		for _, tile := range row {
			_, err := fmt.Fprintf(file, "%d", tile)
			if err != nil {
				return err
			}
		}
		_, err = fmt.Fprintln(file)
		if err != nil {
			return err
		}
	}
	return nil
}
