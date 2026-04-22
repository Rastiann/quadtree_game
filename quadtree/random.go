package quadtree

import (
	"math/rand"
	"time"
)

// GenerateRandomTerrain génère un terrain aléatoire sous forme de quadtree.
func GenerateRandomTerrain(width, height int) Quadtree {
	rand.Seed(time.Now().UnixNano())
	array := make([][]int, height)
	for y := range array {
		array[y] = make([]int, width)
		for x := range array[y] {
			array[y][x] = rand.Intn(5) // Génère un type de sol aléatoire entre 0 et 4
		}
	}
	return *MakeFromArray(array)
}
