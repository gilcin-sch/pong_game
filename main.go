package main

import (
	"fmt"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

const (
	larguraTela    = 800
	alturaTela     = 600
	larguraRaquete = 20
	alturaRaquete  = 100
	tamanhoBola    = 20
)

type Jogo struct {
	jogador1Y         float64
	jogador2Y         float64
	bolaX             float64
	bolaY             float64
	bolaDX            float64
	bolaDY            float64
	pontuacaoJogador1 int
	pontuacaoJogador2 int
}

// Novo Jogo
func NovoJogo() *Jogo {
	return &Jogo{
		jogador1Y: alturaTela/2 - alturaRaquete/2,
		jogador2Y: alturaTela/2 - alturaRaquete/2,
		bolaX:     larguraTela/2 - tamanhoBola/2,
		bolaY:     alturaTela/2 - tamanhoBola/2,
		bolaDX:    4,
		bolaDY:    4,
	}
}

// Atualiza a lógica do jogo
func (g *Jogo) Update() error {
	// Controla o movimento das barras
	if ebiten.IsKeyPressed(ebiten.KeyW) && g.jogador1Y > 0 {
		g.jogador1Y -= 5
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) && g.jogador1Y+float64(alturaRaquete) < alturaTela {
		g.jogador1Y += 5
	}

	if ebiten.IsKeyPressed(ebiten.KeyUp) && g.jogador2Y > 0 {
		g.jogador2Y -= 5
	}
	if ebiten.IsKeyPressed(ebiten.KeyDown) && g.jogador2Y+float64(alturaRaquete) < alturaTela {
		g.jogador2Y += 5
	}

	// Movimenta a bola
	g.bolaX += g.bolaDX
	g.bolaY += g.bolaDY

	// Verifica colisão com o topo e fundo
	if g.bolaY <= 0 || g.bolaY+tamanhoBola >= alturaTela {
		g.bolaDY = -g.bolaDY
	}

	// Verifica colisão com as barras
	if g.bolaX <= larguraRaquete && g.bolaY+tamanhoBola >= g.jogador1Y && g.bolaY <= g.jogador1Y+float64(alturaRaquete) {
		g.bolaDX = -g.bolaDX
	}
	if g.bolaX+tamanhoBola >= larguraTela-larguraRaquete && g.bolaY+tamanhoBola >= g.jogador2Y && g.bolaY <= g.jogador2Y+float64(alturaRaquete) {
		g.bolaDX = -g.bolaDX
	}

	// Verifica se a bola saiu da tela (ponto marcado)
	if g.bolaX <= 0 {
		g.pontuacaoJogador2++
		g.resetarBola()
	}
	if g.bolaX+tamanhoBola >= larguraTela {
		g.pontuacaoJogador1++
		g.resetarBola()
	}

	return nil
}

// Desenha o jogo na tela
func (g *Jogo) Draw(tela *ebiten.Image) {
	tela.Fill(color.RGBA{0, 0, 0, 255}) // Fundo Preto
	// Desenha as barras
	ebitenutil.DrawRect(tela, 0, g.jogador1Y, larguraRaquete, alturaRaquete, color.RGBA{255, 0, 0, 255})                          // Barra do Jogador 1
	ebitenutil.DrawRect(tela, larguraTela-larguraRaquete, g.jogador2Y, larguraRaquete, alturaRaquete, color.RGBA{0, 0, 255, 255}) // Barra do Jogador 2

	// Desenha a bola
	ebitenutil.DrawRect(tela, g.bolaX, g.bolaY, tamanhoBola, tamanhoBola, color.RGBA{255, 255, 255, 255}) // Bola

	// Exibe o placar
	desenharTexto(tela, fmt.Sprintf("Jogador 1: %d", g.pontuacaoJogador1), 50, 20)
	desenharTexto(tela, fmt.Sprintf("Jogador 2: %d", g.pontuacaoJogador2), larguraTela-150, 20)
}

// Função auxiliar para desenhar texto
func desenharTexto(tela *ebiten.Image, texto string, x, y int) {

	ebitenutil.DebugPrintAt(tela, texto, x, y)
}

// Redefine a posição da bola
func (g *Jogo) resetarBola() {
	g.bolaX = larguraTela/2 - tamanhoBola/2
	g.bolaY = alturaTela/2 - tamanhoBola/2
	g.bolaDX = -g.bolaDX
}

// Define o tamanho da tela
func (g *Jogo) Layout(larguraExterna, alturaExterna int) (int, int) {
	return larguraTela, alturaTela
}

func main() {
	jogo := NovoJogo()

	ebiten.SetWindowSize(larguraTela, alturaTela)
	ebiten.SetWindowTitle("Pong")

	if err := ebiten.RunGame(jogo); err != nil {
		log.Fatal(err)
	}
}
