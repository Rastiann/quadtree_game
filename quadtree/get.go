package quadtree

// GetContent remplit le tableau contentHolder à partir d'un quadtree représentant tout le terrain.
func (qt *Quadtree) GetContent(topLeftX, topLeftY int, contentHolder [][]int) {
	for y := 0; y < len(contentHolder); y++ {
		for x := 0; x < len(contentHolder[y]); x++ {
			contentHolder[y][x] = qt.GetTile(topLeftX+x, topLeftY+y)
		}
	}
}
