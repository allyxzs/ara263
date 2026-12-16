# ARA 263 · Fotografia Coletiva

![demo](assets/demo.gif)

![logo](assets/logo.svg)

**Cada olhar conta, a parede é de todos.**

Organiza fotografia coletiva: desafios com participantes/entregas/prazos, álbuns com curadoria, exposição com ocupação da parede e avisos do que falta — tudo local, sem subir foto nenhuma para a nuvem (a grade da página é desenhada, sem fotos reais).

> Local e privado: roda só em `127.0.0.1:2630`, sem rede externa, sem CDN, sem telemetria e sem dependências além da biblioteca padrão. Comunicação externa só aconteceria com endereço/credencial que o próprio usuário indicar; por padrão tudo é simulação/organização local determinística offline, e segredos que aparecerem na entrada são mascarados na saída.

## O que faz

- Núcleo de organização/cálculo do domínio, testável e determinístico (data de referência fixa na demo: 2026-12-16).
- CLI com `demo`, comando principal sobre JSON, `grafico`, `serve` e `--version`.
- API JSON local e página web com identidade visual própria.
- Gráfico SVG gerado pelo próprio código (byte a byte determinístico; `make check` confere com `diff`).

## Demo (saída real conferida)

```console
$ ./bin/ara263 demo
📷 Coletivo Luz da Rua — desafios, álbuns e exposição
Desafios: 3 · participantes: 53 · entregas: 41 (77%)
Desafio em destaque: Sombras do meio-dia
Álbuns: 3 · fotos catalogadas: 177
Exposição: 42/50 obras (84% da parede)
  ⚠ desafio 'Mercados e feiras': faltam 8 entrega(s) (prazo 2026-12-20)
  ⚠ desafio 'Sombras do meio-dia': faltam 4 entrega(s) (prazo 2026-12-31)
  ⚠ álbum 'Noite aberta' sem curador(a)
  token de contato (mascarado): se***3
```

## Print

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Como rodar

```bash
# Go 1.22+, só biblioteca padrão
./bin/ara263 demo
./bin/ara263 organizar exemplo/coletivo-exemplo.json
./bin/ara263 grafico assets/grafico.svg
./bin/ara263 serve   # http://127.0.0.1:2630
make test
make check
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara263","porta":2630}`
- `GET /api/demo` → dados fictícios + resultado
- `POST /api/organizar` → JSON do coletivo → análise

## Testes

`make test` roda a suíte do núcleo, da demo/gráfico determinísticos, do mascaramento de segredo e do servidor (health/demo/POST/página). `make check` repete em espírito a conferência de pasta limpa: testes + gráfico com `diff` + demo + comando principal no exemplo.

## Privacidade

Nenhum dado sai da máquina. Nomes e dados da demo/exemplo são fictícios. Tokens/segredos presentes na entrada nunca são ecoados por inteiro.

## Licença

MIT © 2026 allyxzs. Veja `LICENSE`.
