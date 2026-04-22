package main

import (
	"fmt"
	"image"
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/floor"
)

type Camera struct {
	x, y float64
}

func (c *Camera) Update(playerX, playerY float64) {
	c.x = playerX
	c.y = playerY
}

var (
	tileSheet     *ebiten.Image
	currentFrame  int
	lastFrameTime time.Time
)

const (
	tileWidth      = 32
	tileHeight     = 32
	numberOfFrames = 4
	animationSpeed = 100 // milliseconds
)

func init() {
	var err error
	tileSheet, _, err = ebitenutil.NewImageFromFile("assets/floor.png")
	if err != nil {
		log.Fatal(err)
	}
	lastFrameTime = time.Now()
}

type Game struct {
	floor            *floor.Floor
	playerX, playerY int
	camera           Camera
}

func (g *Game) Update() error {

	// Gestion des portails
	if ebiten.IsKeyPressed(ebiten.KeyT) {
		g.floor.PlacePortal(g.playerX, g.playerY)
	}

	// Téléportation si le joueur marche sur un portail
	g.playerX, g.playerY = g.floor.TeleportIfOnPortal(g.playerX, g.playerY)

	updateAnimation()

	g.camera.Update(float64(g.playerX), float64(g.playerY))

	return nil
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 640, 480 // Set the desired screen width and height
}

func (g *Game) Draw(screen *ebiten.Image) {
	// Draw animated tiles
    // Adjust rendering based on camera's precise position
    drawTile(screen, 0, 0, int(float64(g.playerX)-g.camera.x), int(float64(g.playerY)-g.camera.y)) // Adjust tileX, tileY, screenX, screenY as needed
}

func updateAnimation() {
	now := time.Now()
	if now.Sub(lastFrameTime).Milliseconds() > animationSpeed {
		currentFrame = (currentFrame + 1) % numberOfFrames
		lastFrameTime = now
	}
}

func drawTile(screen *ebiten.Image, tileX, tileY, screenX, screenY int) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(screenX), float64(screenY))
	sx := tileX * tileWidth
	sy := tileY*tileHeight + currentFrame*tileHeight
	screen.DrawImage(tileSheet.SubImage(image.Rect(sx, sy, sx+tileWidth, sy+tileHeight)).(*ebiten.Image), op)
}

func main() {

	// Initialisation du terrain
	f := floor.NewFloor()
	f.Update(configuration.Global.InitialCamX, configuration.Global.InitialCamY)

	// Vérification du point de départ du personnage
	startX, startY := configuration.Global.InitialCamX, configuration.Global.InitialCamY
	if (!f.CanWalkOn(startX, startY)) {
		fmt.Println("Erreur : le point de départ du personnage est sur une case de terrain bloquante.")
		return
	}

	game := &Game{
		floor:   f,
		playerX: startX,
		playerY: startY,
		camera:  Camera{},
	}

	ebiten.RunGame(game)
}
