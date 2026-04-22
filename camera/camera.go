package camera

// Camera définit les caractéristiques de la
// caméra. Pour le moment il s'agit simplement
// des coordonnées absolues de l'endroit où elle
// se trouve mais vous pourrez ajouter des choses
// au besoin lors de votre développement.
type Camera struct {
	X, Y int
}

// types de caméra disponibles
const (
	Static int = iota
	FollowCharacter
)

func (c *Camera) Update(targetX, targetY float64) {
    // Suit en douceur la position cible du personnage
	c.X += int((targetX - float64(c.X)) * 0.1)
	c.Y += int((targetY - float64(c.Y)) * 0.1)
}

