# Como contribuir

Obrigado por ajudar! Issues e pull requests podem ser em português ou inglês.

## Regras do projeto

1. **Somente leitura.** O DiskNexus nunca apaga, move ou altera arquivos. Uma
   limpeza assistida só entra no futuro se for opcional, configurada pelo
   usuário e com confirmação antes de cada ação.
2. **Sem rede e sem telemetria.**
3. **Sem executar outros programas.**
4. **Dependência nova só depois de discutida em uma issue.**

## Rodando o projeto

Precisa do [Go](https://go.dev/dl/) 1.26 ou mais novo.

```sh
go run . C:\            # ou: go run . /home
go test ./...
go vet ./...
gofmt -l .              # não deve listar nenhum arquivo
```

## Ensinando o DiskNexus a reconhecer programas

A base de conhecimento fica em `internal/rules/data/`:

| Arquivo | Vale para |
|---|---|
| `windows.yaml` | Windows |
| `linux.yaml` | Linux |
| `macos.yaml` | macOS |
| `comum.yaml` | todos (pastas como `~/.cache`, `~/.npm`, `~/go/pkg/mod`) |

Uma regra:

```yaml
- id: steam                       # único; minúsculas, números e hífens
  name: Steam                     # nome mostrado no relatório
  category: jogos                 # veja a lista abaixo
  paths:                          # onde a pasta (ou arquivo) fica
    - "{ProgramFilesX86}/Steam"
    - "{Drive}/SteamLibrary"
  details:                        # opcional: onde procurar os maiores itens
    - "steamapps/common/*"
  advice:                         # opcional: orientações de limpeza
    - risk: baixo
      text: >-
        Steam → Configurações → Armazenamento → adicione uma biblioteca em outro
        disco, selecione os jogos e use Mover.
```

### Caminhos

- Use `/` como separador, inclusive para o Windows.
- `*` vale qualquer nome (`MSTeams_*`, `Profiles/*/storage`).
- Comece com `/` (Linux/macOS) ou com um marcador:

| Marcador | Windows | Linux | macOS |
|---|---|---|---|
| `{Home}` | `C:\Users\*` (todos os perfis) | `/home/*` e `/root` | `/Users/*` |
| `{Drive}` | raiz do disco analisado (`D:\`) | — | — |
| `{SystemDrive}` | `C:` | — | — |
| `{Windows}` | `C:\Windows` | — | — |
| `{ProgramFiles}` | `C:\Program Files` | — | — |
| `{ProgramFilesX86}` | `C:\Program Files (x86)` | — | — |
| `{ProgramData}` | `C:\ProgramData` | — | — |
| `{UsersDir}` | `C:\Users` | — | — |

No Windows e no macOS, maiúsculas e minúsculas não fazem diferença; no Linux,
fazem.

### Categorias

`jogos`, `navegadores`, `sistema`, `drivers`, `cache`, `logs`,
`desenvolvimento`, `ia`, `virtualizacao`, `servidores`, `midia`,
`comunicacao`, `produtividade`, `nuvem`, `aplicativos`, `usuario`, `lixeira`.

### Riscos

| Risco | Quando usar |
|---|---|
| `seguro` | é recriado sozinho e nada importante se perde (caches, temporários) |
| `baixo` | perde-se pouco: um recurso, uma configuração, um cache que demora a voltar |
| `medio` | dados precisam ser baixados de novo, logins refeitos, decisões do usuário |
| `alto` | arquivos pessoais ou difíceis de recuperar (fotos, máquinas virtuais) |
| `evite` | não deve ser apagado à mão; explique por quê |

### Como escrever uma boa orientação

- O tamanho mostrado ao lado da orientação é o tamanho da pasta da regra. Se a
  ação só libera uma parte (o cache do navegador, e não o navegador inteiro),
  crie uma regra própria para essa parte, como `chrome-cache`.
- Prefira o caminho pela interface do sistema ou do programa, com os nomes de
  menu exatos ("Configurações → Sistema → Armazenamento"). Quando for um
  comando, escreva o comando completo.
- Diga o que se perde ("você precisa entrar de novo", "o primeiro carregamento
  fica mais lento").
- Termos técnicos ficam no original (cache, shader, logs).

### Pastas agrupadoras

Pastas como `Program Files`, `AppData` e `/home` não são de um programa só.
Marque-as com `container: true` (e só `id` e `paths`): o relatório as abre e
mostra o que tem dentro.

### Quando duas regras apontam para a mesma pasta

Vale a primeira. As regras do sistema vêm antes das de `comum.yaml`. Uma regra
dentro da pasta de outra (o cache do Chrome dentro do Chrome) não vira uma linha
própria na lista principal, mas aparece com o nome dela nos detalhes e com a
orientação dela na lista de limpeza.

### Conferindo

```sh
go test ./internal/rules/   # valida todos os arquivos YAML
go run . C:\                # confira se o programa aparece como esperado
```

## Pull requests

- Um assunto por pull request.
- Código formatado com `gofmt` e testes passando.
- Comportamento novo vem com teste.
- Descreva como você testou (sistema, versão, o que apareceu no relatório).
