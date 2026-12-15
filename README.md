# DiskNexus

Mostra o que está ocupando espaço em um disco ou pasta, do maior para o menor,
identifica a que programa cada pasta pertence e orienta como liberar espaço.

O DiskNexus **só lê**. Ele não apaga, não move e não altera nada: entrega um
relatório e as orientações, e **quem decide e executa é você**.

Funciona no **Windows** (desktop e servidor) e no **Linux** (desktop e servidor).
O suporte a **macOS** é experimental.

## Exemplo

```text
DiskNexus 0.1.0 · relatório de armazenamento
Somente leitura: nenhum arquivo foi alterado.

Local analisado   C:\
Disco             475,8 GB no total · 410,8 GB usados (86%) · 65,1 GB livres
Varredura         412,0 GB em 662.100 arquivos e 118.992 pastas · 16s

O QUE MAIS OCUPA ESPAÇO (do maior para o menor)

   #    Tamanho     %   Item
   1   221,0 GB   54%   Steam · Jogos
                        C:\Program Files (x86)\Steam
                        ├─ Path of Exile 2                    143,7 GB
                        ├─ Counter-Strike Global Offensive     66,8 GB
                        └─ Workshop da Steam (mods e mapas)     6,9 GB
   2    50,6 GB   12%   Riot Games · Jogos
   …

RESUMO POR CATEGORIA

  Jogos                          272,8 GB   66%  ████████████████████
  Sistema operacional             63,5 GB   15%  █████
  …

COMO LIBERAR ESPAÇO
Você decide o que fazer. O DiskNexus só orienta; ele nunca apaga nada.

▸ SEGURO · é recriado automaticamente; nada importante se perde
     8,3 GB  Cache de shaders (NVIDIA)
             C:\Users\<usuario>\AppData\Local\NVIDIA\DXCache
             Com os jogos fechados, apague o conteúdo destas pastas. …
```

## Como usar

```sh
disknexus C:\                           # um disco inteiro no Windows
disknexus /                             # o sistema inteiro no Linux
disknexus "D:\Meus Jogos"               # só uma pasta
disknexus -top 30 -o relatorio.md C:\   # salva em Markdown
sudo disknexus -format json -o relatorio.json /var
```

| Opção | O que faz |
|---|---|
| `-top N` | itens na lista principal (padrão 20; `0` mostra todos) |
| `-details N` | maiores itens mostrados dentro de cada um (padrão 3) |
| `-format F` | `text`, `markdown` ou `json` (com `-o`, vem da extensão do arquivo) |
| `-o ARQUIVO` | salva o relatório em um arquivo |
| `-force` | permite substituir o arquivo de `-o` se ele já existir |
| `-anonymize` | troca os nomes de usuário nos caminhos por `<usuario>` |
| `-cross-mounts` | entra em outros discos montados dentro do caminho (Linux e macOS) |
| `-workers N` | pastas lidas ao mesmo tempo |
| `-quiet` | não mostra o progresso durante a leitura |

Sem permissão de administrador (ou `sudo`), algumas pastas do sistema não podem
ser lidas. O relatório avisa quantas ficaram de fora.

## Instalação

**Executável pronto:** baixe o arquivo do seu sistema na página de
[Releases](https://github.com/t1lt45/disknexus/releases). Não precisa instalar
nada.

**Compilando** (precisa do [Go](https://go.dev/dl/) 1.26 ou mais novo):

```sh
go install github.com/t1lt45/disknexus@latest
```

ou, a partir do código:

```sh
git clone https://github.com/t1lt45/disknexus
cd disknexus
go build -trimpath -o disknexus .
# para outro sistema: GOOS=linux GOARCH=amd64 go build -trimpath -o disknexus .
```

## Princípios

1. **Somente leitura.** Só nomes e tamanhos são lidos; o conteúdo dos arquivos
   nunca é aberto.
2. **A decisão é sua.** As orientações dizem o que fazer, o risco e o caminho no
   sistema, mas a ação é sempre do usuário. Se no futuro existir limpeza
   assistida, ela será opcional, configurada por você e pedirá confirmação antes
   de qualquer ação.
3. **Privacidade.** Sem rede, sem telemetria, sem contas. Nada sai do seu
   computador. Detalhes em [PRIVACY.md](PRIVACY.md).
4. **Seguro por padrão.** Links simbólicos e junções não são seguidos, outros
   discos montados ficam de fora e um relatório salvo nunca sobrescreve um
   arquivo existente sem `-force`.

## Como os números são calculados

- Tamanhos em base 1024 (1 GB = 1024³ bytes), como o Explorador do Windows e o
  `df -h`.
- No Linux e no macOS, conta o espaço realmente ocupado no disco (como o `du`) e
  arquivos com vários hard links entram uma vez só.
- No Windows, conta o tamanho dos arquivos. Arquivos do OneDrive que estão só na
  nuvem contam zero. Hard links (comuns em `C:\Windows\WinSxS`) entram em cada
  lugar onde aparecem, como no Explorador, então a pasta do Windows pode parecer
  maior do que é.
- Cada pasta é contada uma vez: quando um programa é reconhecido (por exemplo,
  o Chrome dentro de `AppData`), ele vira uma linha própria e o tamanho dele sai
  da pasta de cima.

## Contribuindo

A forma mais fácil de ajudar é ensinar o DiskNexus a reconhecer mais programas.
As regras ficam em arquivos YAML simples, sem precisar saber Go. Veja o
[CONTRIBUTING.md](CONTRIBUTING.md).

Para reportar uma falha de segurança, siga o [SECURITY.md](SECURITY.md).

## Próximos passos

- Interface interativa no terminal para navegar pelas pastas.
- Relatório em HTML.
- Comparar duas varreduras e mostrar o que cresceu.
- Textos em inglês.
- Testes em macOS.
- Limpeza assistida, opcional e sempre com a confirmação do usuário.

## Licença

[Apache-2.0](LICENSE).

## Apoie

Se o DiskNexus te ajudou, considere apoiar em [ko-fi.com/t1lt45](https://ko-fi.com/t1lt45).
