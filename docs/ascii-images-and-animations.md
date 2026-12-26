# Guia de Imagens ASCII e Animações no Terminal

Pesquisa técnica sobre algoritmos de conversão de imagens para arte em texto, técnicas de renderização em terminal e animações fluidas em Go com `tcell/v3` (stack atual do repositório `bash-and-slash`).

---

## 1. Fundamentos: Transformando Imagens em ASCII

### 1.1 Correção de Proporção (*Aspect Ratio*)
Caracteres monoespaçados em terminais costumam ser cerca de duas vezes mais altos que largos (proporção aproximada de `1:2`).

- **Problema:** mapear 1 pixel diretamente para 1 caractere estica a imagem verticalmente.
- **Solução:** ao redimensionar a imagem para a largura alvo do terminal, multiplique a altura por `0.5` (ou use técnicas de sub-pixel como meios-blocos, descritas na seção 2.2).

```text
altura_alvo = int(altura_original * (largura_alvo / largura_original) * 0.5)
```

### 1.2 Luminância (Conversão para Escala de Cinza)
A percepção humana de brilho é mais sensível ao verde e menos ao azul. Em vez de tirar uma média simples de `(R + G + B) / 3`, usam-se pesos padrão (ITU-R BT.601):

```text
Luminância = 0.299 * R + 0.587 * G + 0.114 * B
```

### 1.3 Rampas de Densidade (*Density Ramps*)
A luminância normalizada (`0.0` a `1.0`) é mapeada para um caractere com "peso visual" proporcional:

```text
Curta:  " .:-=+*#%@"
Longa:  " `.-':_,^=;<>/+!ufts*?X#$B&8%WM"
```

```text
índice = floor(luminância * (len(rampa) - 1))
```

- Em **fundo escuro**, valores mais claros recebem caracteres mais densos (`@`, `W`, `M`).
- Em **fundo claro**, a ordem é invertida.

### 1.4 *Dithering* (Redução de Banding)
Ao converter gradientes contínuos em poucos níveis discretos de caracteres, surgem faixas visuais (*banding*). O *dithering* espalha o erro de quantização:

| Técnica | Como funciona | Melhor uso |
|---|---|---|
| **Ordered Dithering (Bayer)** | Compara o brilho do pixel com uma matriz de limiar fixa (`2×2`, `4×4` ou `8×8`). | Muito rápido e sem estado — ideal para **animações em tempo real**. |
| **Error Diffusion (Floyd-Steinberg)** | Calcula a diferença entre o pixel original e o escolhido e distribui para vizinhos (direita, baixo-esquerda, baixo, baixo-direita). | Preserva bordas finas e gradientes suaves — ideal para **imagens estáticas**. |

---

## 2. Técnicas Avançadas de Renderização

### 2.1 Blocos de Sombreamento Unicode
Em vez de letras e símbolos alfanuméricos, usam-se caracteres de preenchimento parcial:

- `░` (25%)
- `▒` (50%)
- `▓` (75%)
- `█` (100%)

### 2.2 Meios-Blocos (`▀` / `▄`) + Truecolor 24-bit
É o melhor equilíbrio entre fidelidade visual, desempenho e compatibilidade para terminais modernos. Cada célula do terminal representa **dois pixels empilhados verticalmente**, resolvendo a proporção `1:2` e dobrando a resolução vertical:

- Define-se a cor de **fundo** (*background*) como a cor RGB do pixel de **cima**.
- Define-se a cor de **texto** (*foreground*) como a cor RGB do pixel de **baixo**.
- Imprime-se o caractere **Lower Half Block** (`▄`, `U+2584`).

Sequência ANSI equivalente para uma célula (topo vermelho, base azul):

```text
\x1b[48;2;255;0;0m\x1b[38;2;0;0;255m▄\x1b[0m
```

### 2.3 Blocos de Quadrante
Caracteres como `▘`, `▗`, `▖`, `▝`, `▚`, `▞`, `█` dividem a célula em uma grade `2×2`. Aumentam a fidelidade horizontal e vertical, mas exigem alinhamento preciso de fonte e heurística de escolha de cor/padrão.

### 2.4 Matriz Braille Unicode (`U+2800`)
Cada caractere Braille contém uma grade de **`2×4` pontos** (8 bits por célula), quadruplicando a resolução aparente em comparação ao ASCII tradicional:

1. Redimensione a imagem para blocos de `2×4` pixels por célula.
2. Converta cada sub-pixel para ligado/desligado (limiar ou *dithering*).
3. Calcule a máscara de bits:
   - Coluna 1 (linhas 1 a 4): `1`, `2`, `4`, `64`
   - Coluna 2 (linhas 1 a 4): `8`, `16`, `32`, `128`
4. Some a máscara ao código base `U+2800` para obter o caractere Braille exato.

### 2.5 Códigos de Escape ANSI Essenciais
Para manipulação direta do terminal (quando não há biblioteca TUI):

| Ação | Código ANSI |
|---|---|
| Ocultar cursor | `\033[?25l` |
| Mostrar cursor | `\033[?25h` |
| Cursor para início (1,1) | `\033[H` |
| Posicionar cursor em linha/coluna | `\033[r;cH` |
| Cor de texto Truecolor (24-bit) | `\033[38;2;R;G;Bm` |
| Cor de fundo Truecolor (24-bit) | `\033[48;2;R;G;Bm` |
| Resetar estilo | `\033[0m` |

---

## 3. Técnicas de Animação no Terminal

### 3.1 *Alternate Screen Buffer*
Sempre renderize animações e jogos no buffer alternativo do terminal. Assim, o histórico de comandos do usuário permanece intacto ao sair do programa.

### 3.2 *Double Buffering* e *Delta Rendering*
Evite limpar a tela inteira (`clear` ou `\033[2J`) a cada frame — isso causa *flicker* (cintilação). Em vez disso:

1. Mantenha dois buffers em memória: *front buffer* (estado atual na tela) e *back buffer* (próximo frame).
2. Compare as células e envie para o terminal **apenas as células que mudaram**.

### 3.3 Taxa de Quadros (*Frame Rate*)
- **30 FPS (~33 ms por frame):** alvo ideal para animações fluidas no terminal com bom desempenho mesmo em multiplexadores como `tmux` ou sessões SSH.
- **60 FPS:** viável em terminais modernos acelerados por GPU (Kitty, Alacritty, WezTerm), mas pode sofrer latência em SSH/`tmux`.
- Use *tickers* de taxa fixa (`time.NewTicker`) em vez de *busy-loops*.

### 3.4 Boas Práticas e Armadilhas
- **Largura de caracteres Unicode:** evite emojis e caracteres de largura variável em arte alinhada, pois cada emulador/fonte pode desenhá-los com larguras diferentes. Prefira ASCII padrão, caracteres de borda (*box-drawing*), blocos e Braille.
- **Padding uniforme de frames:** garanta que todos os frames de uma animação tenham exatamente a mesma largura e altura (preenchendo espaços à direita). Frames desalinhados deixam "lixo visual" da renderização anterior.

---

## 4. Implementação em Go com `tcell/v3`

O repositório `bash-and-slash` utiliza `github.com/gdamore/tcell/v3` (`v3.6.0` no `go.mod`). Conforme verificado na documentação oficial da v3.6.0 via **Context7**:

### 4.1 Mudanças importantes da v3 (`CHANGESv3.md`)
- `SetCell` e `SetContents` foram **removidos** → use **`s.Put(col, row, str, style)`** (melhor suporte a *grapheme clusters*).
- `GetContents` foi **removido** → use **`s.Get`**.
- Para desenhar strings inteiras estilizadas, use **`s.PutStrStyled(x, y, str, style)`**.
- Os eventos são lidos pelo canal **`s.EventQ()`**, permitindo uso direto em `select` junto com `time.NewTicker`.

### 4.2 Cores 24-bit no `tcell/v3`
O `tcell/v3` suporta Truecolor (24-bit) automaticamente quando o terminal declara suporte (ex.: `COLORTERM=truecolor` ou `TERM` com sufixo `-truecolor`/`-direct`, e no Windows). Pode ser desativado com `TCELL_TRUECOLOR=disable`.

### 4.3 Exemplo mínimo de animação (`tcell/v3`)

```go
package main

import (
	"log"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

func main() {
	s, err := tcell.NewScreen()
	if err != nil {
		log.Fatalf("%+v", err)
	}
	if err := s.Init(); err != nil {
		log.Fatalf("%+v", err)
	}
	defer func() {
		maybePanic := recover()
		s.Fini()
		if maybePanic != nil {
			panic(maybePanic)
		}
	}()

	defStyle := tcell.StyleDefault.Foreground(color.Reset).Background(color.Reset)
	s.SetStyle(defStyle)

	frames := [][]string{
		{
			"  (o_o)  ",
			"  /| |\\  ",
			"  /   \\  ",
		},
		{
			"  (o_o)/ ",
			"  /| |   ",
			"  /   \\  ",
		},
	}

	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	frameIdx := 0
	for {
		s.Clear()
		for row, line := range frames[frameIdx] {
			s.PutStrStyled(2, 2+row, line, defStyle)
		}
		s.Show()

		select {
		case ev := <-s.EventQ():
			switch ev := ev.(type) {
			case *tcell.EventResize:
				s.Sync()
			case *tcell.EventKey:
				if ev.Key() == tcell.KeyEscape || ev.Key() == tcell.KeyCtrlC || ev.Str() == "q" {
					return
				}
			}
		case <-ticker.C:
			frameIdx = (frameIdx + 1) % len(frames)
		}
	}
}
```

---

## 5. Recomendações para o `bash-and-slash`

1. **Sprites e personagens:** use frames ASCII/Unicode com **largura e altura idênticas** (padded com espaços) para evitar sobras visuais durante animações de ataque, dano e *idle*.
2. **Cenários e efeitos coloridos:** quando precisar de maior riqueza visual sem depender de fontes especiais, combine `tcell/v3` com **meios-blocos (`▄`)** e cores RGB.
3. **Renderização:** continue usando o ciclo nativo `s.Clear()` → `s.Put` / `s.PutStrStyled` → `s.Show()` do `tcell/v3`, que já faz *double buffering* e *delta rendering* automaticamente.
4. **Loop de animação:** mantenha um único `select` entre `s.EventQ()` e `time.NewTicker` para evitar condições de corrida e travamentos de entrada.

---

## Referências

- **Context7 (`/gdamore/tcell/v3.6.0`):** `TUTORIAL.md`, `CHANGESv3.md` e `README.md` oficiais do `tcell/v3`.
- **Pesquisa Web:** algoritmos de conversão de imagem para ASCII (luminância ITU-R BT.601, *dithering* Bayer e Floyd-Steinberg), renderização com meios-blocos (`▀`/`▄`) + ANSI Truecolor 24-bit, matriz Braille Unicode (`U+2800`) e técnicas de animação em terminal (*double buffering*, *delta rendering*, *alternate screen buffer*).
