package floor

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/quadtree"
)

type Portal struct {
	x, y int
}

// Update se charge de stocker dans la structure interne (un tableau)
// de f une représentation de la partie visible du terrain à partir
// des coordonnées absolues de la case sur laquelle se situe la
// caméra.
//
// On aurait pu se passer de cette fonction et tout faire dans Draw.
// Mais cela permet de découpler le calcul de l'affichage.
func (f *Floor) Update(camXPos, camYPos int) {
	if configuration.Global.LockCameraToBounds {
		camXPos, camYPos = f.adjustCameraPosition(camXPos, camYPos)
	}
	topLeftX := camXPos - configuration.Global.ScreenCenterTileX
	topLeftY := camYPos - configuration.Global.ScreenCenterTileY
	switch configuration.Global.FloorKind {
	case GridFloor:
		f.updateGridFloor(topLeftX, topLeftY)
	case FromFileFloor:
		f.updateFromFileFloor(topLeftX, topLeftY)
	case QuadTreeFloor:
		if configuration.Global.RandomTerrain {
			f.quadtreeContent = quadtree.GenerateRandomTerrain(configuration.Global.RandomTerrainWidth, configuration.Global.RandomTerrainHeight)
		}
		f.updateQuadtreeFloor(topLeftX, topLeftY)
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyP) {
		configuration.Global.NumTileX++
		configuration.Global.NumTileY++
		configuration.SetComputedFields()

		f.content = make([][]int, configuration.Global.NumTileY)
		for i := range f.content {
			f.content[i] = make([]int, configuration.Global.NumTileX)
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyO) && configuration.Global.NumTileX > 1 && configuration.Global.NumTileY > 1  {
		configuration.Global.NumTileX--
		configuration.Global.NumTileY--

		configuration.SetComputedFields() // on recalcule l'affichage

		f.content = make([][]int, configuration.Global.NumTileY)
		for i := range f.content {
			f.content[i] = make([]int, configuration.Global.NumTileX)
		}
	}
}

// adjustCameraPosition ajuste la position de la caméra pour qu'elle ne montre pas de zones noires.
func (f *Floor) adjustCameraPosition(camXPos, camYPos int) (int, int) {
	maxCamX := len(f.content[0]) - configuration.Global.ScreenCenterTileX - 1
	maxCamY := len(f.content) - configuration.Global.ScreenCenterTileY - 1

	if camXPos < configuration.Global.ScreenCenterTileX {
		camXPos = configuration.Global.ScreenCenterTileX
	} else if camXPos > maxCamX {
		camXPos = maxCamX
	}

	if camYPos < configuration.Global.ScreenCenterTileY {
		camYPos = configuration.Global.ScreenCenterTileY
	} else if camYPos > maxCamY {
		camYPos = maxCamY
	}

	return camXPos, camYPos
}

// PlacePortal place un portail à la position actuelle du joueur.
func (f *Floor) PlacePortal(x, y int) {
	if f.portal1 == nil {
		f.portal1 = &Portal{x, y}
	} else if f.portal2 == nil {
		f.portal2 = &Portal{x, y}
	} else {
		f.portal1 = f.portal2
		f.portal2 = &Portal{x, y}
	}
}

// TeleportIfOnPortal téléporte le joueur s'il marche sur un portail.
func (f *Floor) TeleportIfOnPortal(x, y int) (int, int) {
	if f.portal1 != nil && x == f.portal1.x && y == f.portal1.y {
		return f.portal2.x, f.portal2.y
	}
	if f.portal2 != nil && x == f.portal2.x && y == f.portal2.y {
		return f.portal1.x, f.portal1.y
	}
	return x, y
}

// le sol est un quadrillage de tuiles d'herbe et de tuiles de désert
func (f *Floor) updateGridFloor(topLeftX, topLeftY int) {
	for y := 0; y < len(f.content); y++ {
		for x := 0; x < len(f.content[y]); x++ {
			absX := (topLeftX + x + len(f.content[0])) % len(f.content[0])
			absY := (topLeftY + y + len(f.content)) % len(f.content)
			f.content[y][x] = ((absX % 2) + (absY % 2)) % 2
		}
	}
}

// le sol est récupéré depuis un fichier texte
func (f *Floor) updateFromFileFloor(topLeftX, topLeftY int) {
	for y := 0; y < len(f.content); y++ {
		for x := 0; x < len(f.content[y]); x++ {
			absX := (topLeftX + x + len(f.fullContent[0])) % len(f.fullContent[0])
			absY := (topLeftY + y + len(f.fullContent)) % len(f.fullContent)
			if absY >= 0 && absY < len(f.fullContent) && absX >= 0 && absX < len(f.fullContent[absY]) {
				f.content[y][x] = f.fullContent[absY][absX]
			} else {
				f.content[y][x] = -1
			}
		}
	}
}

// le sol est récupéré depuis un quadtree, qui a été lu dans un fichier
func (f *Floor) updateQuadtreeFloor(topLeftX, topLeftY int) {
	for y := 0; y < len(f.content); y++ {
		for x := 0; x < len(f.content[y]); x++ {
			absX := (topLeftX + x + f.quadtreeContent.Width) % f.quadtreeContent.Width
			absY := (topLeftY + y + f.quadtreeContent.Height) % f.quadtreeContent.Height
			f.content[y][x] = f.quadtreeContent.GetTile(absX, absY)
		}
	}
}
