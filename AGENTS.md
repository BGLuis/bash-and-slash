# AGENTS.md

Instruções canônicas para agentes que trabalharem neste repositório.

## Contexto do Projeto

- **Nome:** `bash-and-slash` (`github.com/BGLuis/bash-and-slash`)
- **Tipo:** RPG de terminal em Go
- **Desafio:** [CLI Dungeon](https://github.com/BGLuis/cli-dungeon)

## Regra Obrigatória de IA (CLI Dungeon)

Conforme as regras oficiais em `REGRAS.md` do repositório `BGLuis/cli-dungeon`:

- Todo o desenvolvimento do jogo — arquitetura, design, código e depuração — deve ser feito exclusivamente com o **modelo de IA mais leve/barato disponível, com effort no mínimo** (Helium no mínimo), além de revisões e edições manuais da pessoa autora.
- Não troque para um modelo mais forte ou modo de raciocínio avançado para arquitetar o projeto ou destravar bugs.
- Não use agentes autônomos rodando modelos frontier por baixo dos panos.

## Escopo Mínimo Obrigatório (4 Pilares)

O RPG deve rodar no terminal e implementar os 4 pilares do desafio:

1. **Início:** fluxo claro de entrada no jogo (menu inicial, título, introdução ou escolha básica de personagem) com transição para a partida.
2. **Batalha:** combate jogável no terminal (por turnos ou em tempo real) com escolhas reais para o jogador (ex.: atacar, defender, usar item, habilidade, fugir) e recompensas ao vencer (ex.: ouro, XP, itens).
3. **Loja:** local ou menu onde o jogador gasta recursos obtidos na partida para comprar itens, poções, equipamentos ou melhorias que impactam as batalhas.
4. **Fim (Vitória e Derrota):**
   - **Derrota (*Game Over*):** mensagem clara quando o jogador perde todos os pontos de vida ou falha no objetivo, com opção de reiniciar ou sair.
   - **Vitória (obrigatório):** condição de vitória clara e alcançável (ex.: derrotar um chefe final, completar andares/batalhas ou atingir um objetivo final).

## Stack

- **Linguagem:** Go (`go.mod` inicializado em `github.com/BGLuis/bash-and-slash`).
- **Interface de terminal:** em aberto (pode ser `stdin`/`stdout` puro ou biblioteca TUI). A escolha e a arquitetura ficam para o desenvolvimento.

## Checklist de Submissão (`BGLuis/cli-dungeon`)

- [ ] Código-fonte completo do RPG de terminal.
- [ ] `README.md` e `README.en.md` atualizados com instruções reais de instalação e execução.
- [ ] Registro explícito do modelo de IA, plataforma e nível de effort utilizados.
- [ ] Vídeo curto ou GIF de até 30 segundos demonstrando o fluxo principal (início, batalha, loja e fim/vitória).
- [ ] Submissão via fork de `BGLuis/cli-dungeon`, adicionando uma linha em `SUBMISSIONS.md` e abrindo um Pull Request com o template do desafio.

## Convenções do Repositório

- **Commits:** Conventional Commits em inglês (`feat:`, `fix:`, `docs:`, `chore:`, `test:`).
- **Documentação:** manter `README.md` (Português BR) e `README.en.md` (English) sincronizados, com **um único idioma por arquivo**.
- **Badges, banner e contribuidores:** usar exclusivamente `https://shieldcn.dev`.
