# ARA 748 — Cache de CI

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="logo ARA 748">

**Pipelines rápidas reaproveitando o que não mudou — a parede de escaninhos de correio do seu CI.**

O ARA 748 simula o cache do seu pipeline antes de você gastar minutos de runner: a **chave** de cada job é o SHA-256 de comando + ambiente + entradas (lockfile, config…) ordenadas, então mudar o lockfile invalida só quem depende dele. A simulação roda a sequência de jobs contra uma parede de escaninhos com **capacidade limitada, despejo LRU** (sai o menos usado recentemente), **TTL** de expiração e item "grande demais" que nunca guarda — e fecha a conta: hits, misses, taxa, ocupação e **segundos economizados**. Só stdlib do Go, 100% local.

![print dos escaninhos de correio](assets/print.png)

## Exemplo real (demo)

`./bin/ara748 demo` simula 11 execuções fictícias (referência fixa 2026-12-16): pipeline frio, repetição com hits, lockfile novo, imagem Docker de 900 MiB despejando escaninhos e o retorno tardio:

```text
Cache de CI: 4 hits, 7 misses (taxa 36%) · ocupação 1.4 GiB de 1.5 GiB · TTL 240 min
Tempo: 1613s sem cache → 1028s com cache (economia de 585s, 36%)
Veredito: cache útil, mas há miss evitável (chave instável ou TTL curto?)
  ✉· [min   0] instalar-deps          miss          chave 0506a951a839…
  ✉· [min   3] compilar               miss          chave 96260e97ff3b…
  ✉· [min   6] testes                 miss          chave 660c69c26141…
  ✉✓ [min  40] instalar-deps          hit           chave 0506a951a839… economizou 95s
  ✉✓ [min  42] compilar               hit           chave 96260e97ff3b… economizou 140s
  ✉✓ [min  45] testes                 hit           chave 660c69c26141… economizou 210s
  ✉· [min 150] instalar-deps          miss          chave 3ed8cedd95c1…
  ✉✓ [min 153] compilar               hit           chave 96260e97ff3b… economizou 140s
  ✉· [min 165] imagem-docker          miss          chave f6fecb2234e9… despejou: instalar-deps, testes, instalar-deps
  ✉· [min 170] testes                 miss          chave 660c69c26141…
  ✉· [min 400] instalar-deps          miss          chave 0506a951a839… despejou: compilar
Escaninhos ocupados (mais recente → mais antigo):
  ▦ instalar-deps · 0506a951… · 480 MiB
  ▦ testes · 660c69c2… · 90 MiB
  ▦ imagem-docker · f6fecb22… · 900 MiB
```

A lição da demo: a imagem de 900 MiB num cache de 1,5 GiB despeja justamente o que o próximo pipeline queria reaproveitar — separar o cache de imagem ou aumentar a capacidade muda o jogo, e a simulação mostra isso em segundos.

![gráfico dos escaninhos e do tempo](assets/grafico.svg)

## Como rodar (CLI)

Requer Go 1.22+ (só biblioteca padrão).

```bash
./bin/ara748 demo                          # simulação determinística de exemplo
./bin/ara748 simular exemplo/pipeline.json # simula o seu pipeline
./bin/ara748 simular --json pipeline.json  # relatório em JSON (CI/scripts)
cat pipeline.json | ./bin/ara748 simular   # ou pelo stdin
./bin/ara748 grafico assets/grafico.svg    # regenera o SVG (determinístico)
./bin/ara748 serve                         # interface web local
./bin/ara748 --version
```

Formato: `{"capacidade_bytes":…,"ttl_min":240,"jobs":[{"nome":"instalar-deps","entradas":[{"nome":"lockfile","hash":"lock-v42"}],"comando":"instalar --congelado","ambiente":{"SO":"ubuntu-24.04"},"tamanho_bytes":503316480,"duracao_seg":95,"minuto":0}]}` — `minuto` é o relógio lógico da simulação (para o TTL).

## Interface web

`./bin/ara748 serve` abre a **parede de escaninhos** em <http://127.0.0.1:7480>: cada execução é um escaninho de madeira com etiqueta do job, carimbo HIT/MISS/EXPIRADO, chave e economia — mais placar e editor para simular outro pipeline.

API JSON (só localhost):

- `GET /api/health` → `{"ok":true,"agente":"ara748","versao":"1.0.0","porta":7480}`
- `GET /api/demo` → relatório da demo
- `POST /api/simular` com a configuração do pipeline → passos, totais e escaninhos

## Testes

```bash
make test    # go vet + go test (chave, hit/miss/TTL/LRU, servidor)
make check   # testes + gráfico byte a byte + demo + exemplo
```

## Privacidade

Tudo roda localmente: sem rede externa, sem CDN, sem telemetria e sem dependências. O servidor escuta só em `127.0.0.1:7480` e a configuração do seu pipeline nunca sai da máquina.

## Licença

MIT © 2026 allyxzs. Família ARA 7xx — Engenharia & Qualidade.
