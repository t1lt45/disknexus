# DiskNexus

Mostra o que está ocupando espaço em um disco ou pasta, do maior para o menor,
identifica a que programa cada pasta pertence e orienta como liberar espaço.

O DiskNexus **só lê**. Ele não apaga, não move e não altera nada: entrega um
relatório e as orientações, e **quem decide e executa é você**.

Funciona no **Windows** (desktop e servidor) e no **Linux** (desktop e servidor).
O suporte a **macOS** é experimental.

![Relatório do DiskNexus no disco C: de um Windows](docs/exemplo.png)

*Exemplo do relatório (`disknexus -anonymize -top 6 C:\`). Os nomes de jogos,
pastas e arquivos são fictícios; o formato e as orientações são os que a
ferramenta gera.*

## Por que existe

O disco do meu computador estava quase cheio, e o Windows não deixava claro o
que estava ocupando o espaço. A tela de armazenamento das Configurações mostra
categorias genéricas ("Aplicativos", "Outros", "Arquivos temporários"), mas não
diz que um único jogo ocupa 140 GB, que o cache de shaders da placa de vídeo
passou de 8 GB ou que o navegador baixou um modelo de IA de 4 GB sem avisar.

Já existem boas ferramentas que mostram o tamanho das pastas, como WinDirStat,
WizTree e TreeSize no Windows ou ncdu e gdu no Linux. O DiskNexus vai um passo
além:

- **Diz o que é cada coisa.** Em vez de só `C:\ProgramData\NVIDIA Corporation`,
  mostra "NVIDIA (drivers e NVIDIA App)", agrupa as pastas espalhadas de um
  mesmo programa e classifica por categoria.
- **Diz o que fazer.** Para cada item reconhecido, explica como liberar espaço
  pelo caminho certo (pelo próprio programa ou pelo sistema), com o nível de
  risco, e avisa o que nunca deve ser apagado à mão.
- **Funciona igual em vários sistemas.** O mesmo executável e o mesmo relatório
  no Windows, no Linux, em desktops e em servidores sem interface gráfica, com
  saída em texto, Markdown ou JSON.
- **Não decide por você.** Ele só lê e orienta; nenhum arquivo é apagado.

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

**Armazenamento**

- Interface interativa no terminal para navegar pelas pastas.
- Relatório em HTML.
- Comparar duas varreduras e mostrar o que cresceu.
- Textos em inglês.
- Testes em macOS.
- Limpeza assistida, opcional e sempre com a confirmação do usuário.

**Triagem de segurança do computador (em estudo)**

Um disco que enche sem explicação às vezes é sintoma de algo pior. A ideia é
um segundo modo de relatório que ajude a perceber programas que estão rodando
ou instalados sem que o usuário saiba:

- programas que iniciam sozinhos com o sistema (inicialização, tarefas
  agendadas, serviços que não são do sistema), perguntando se você os
  reconhece;
- executáveis em pastas muito usadas por ataques (temporários, `AppData`,
  `ProgramData`, pastas públicas);
- processos rodando a partir de locais incomuns ou sem assinatura digital;
- extensões de navegador instaladas;
- um mapa de exposição: onde ficam no computador os dados que ladrões de
  informação procuram (cookies e senhas de navegador, carteiras de criptomoeda,
  chaves de API), mostrando só **onde** estão, nunca o conteúdo.

Seguirá os mesmos princípios: só leitura, sem rede, e nenhuma ação sem a
decisão do usuário. Não substitui um antivírus; é uma ferramenta de
visibilidade.

## Licença

[Apache-2.0](LICENSE).

## Apoie

Se o DiskNexus te ajudou, considere apoiar em [ko-fi.com/t1lt45](https://ko-fi.com/t1lt45).
