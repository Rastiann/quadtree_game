package quadtree

// MakeFromArray initialise un quadtree à partir d'un tableau représentant un terrain.
func MakeFromArray(array [][]int) *Quadtree {
	height := len(array)
	width := len(array[0])
	root := makeNode(array, 0, 0, width, height)
	return &Quadtree{
		Width:  width,
		Height: height,
		root:   root,
	}
}

// makeNode est une fonction récursive qui crée un nœud de quadtree à partir d'un tableau.
func makeNode(array [][]int, topLeftX, topLeftY, width, height int) *node {
	if width == 1 && height == 1 {
		return &node{
			topLeftX: topLeftX,
			topLeftY: topLeftY,
			width:    width,
			height:   height,
			content:  array[topLeftY][topLeftX],
			isLeaf:   true,
		}
	}

	midX := width / 2
	midY := height / 2

	topLeftNode := makeNode(array, topLeftX, topLeftY, midX, midY)
	topRightNode := makeNode(array, topLeftX+midX, topLeftY, width-midX, midY)
	bottomLeftNode := makeNode(array, topLeftX, topLeftY+midY, midX, height-midY)
	bottomRightNode := makeNode(array, topLeftX+midX, topLeftY+midY, width-midX, height-midY)

	if topLeftNode.isLeaf && topRightNode.isLeaf && bottomLeftNode.isLeaf && bottomRightNode.isLeaf &&
		topLeftNode.content == topRightNode.content && topRightNode.content == bottomLeftNode.content && bottomLeftNode.content == bottomRightNode.content {
		return &node{
			topLeftX: topLeftX,
			topLeftY: topLeftY,
			width:    width,
			height:   height,
			content:  topLeftNode.content,
			isLeaf:   true,
		}
	}

	return &node{
		topLeftX:        topLeftX,
		topLeftY:        topLeftY,
		width:           width,
		height:          height,
		isLeaf:          false,
		topLeftNode:     topLeftNode,
		topRightNode:    topRightNode,
		bottomLeftNode:  bottomLeftNode,
		bottomRightNode: bottomRightNode,
	}
}
