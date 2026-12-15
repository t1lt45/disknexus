# Segurança

## Como reportar uma vulnerabilidade

Não abra uma issue pública. Use o reporte privado do GitHub: na página do
repositório, **Security → Report a vulnerability**.

Inclua, se puder:

- versão do DiskNexus (`disknexus -version`) e sistema operacional;
- passos para reproduzir e o impacto que você observou;
- uma prova de conceito mínima.

O primeiro retorno sai em até 7 dias. A correção e a divulgação são combinadas
com quem reportou, e o crédito é dado na release, se você quiser.

## Versões com correção

Só a versão mais recente recebe correções de segurança.

## Como o DiskNexus foi pensado

O que a ferramenta faz e deixa de fazer, para quem quiser auditar:

- **Somente leitura.** O programa lista pastas e lê metadados (nome e tamanho).
  Nunca abre o conteúdo de arquivos e nunca apaga, move ou altera nada. A única
  escrita é o relatório pedido com `-o`, criado com permissão restrita (0600 no
  Linux e no macOS) e que não substitui um arquivo existente sem `-force`.
- **Sem rede.** Não há código de rede: nada é enviado nem baixado.
- **Sem comandos externos.** O programa não executa outros programas. As
  orientações de limpeza são só texto; quem executa é o usuário.
- **Sem seguir links.** Links simbólicos e junções do Windows não são seguidos,
  o que evita loops e leitura fora do caminho escolhido.
- **Saída neutralizada.** Caracteres de controle e de direção de texto em nomes
  de arquivos são trocados por `?` antes de ir para o terminal ou para o
  Markdown, para que um nome malicioso não injete sequências no terminal.
- **Regras embutidas.** A base de conhecimento (YAML) é compilada dentro do
  executável e validada nos testes; nada é carregado de fora em tempo de execução.
- **Poucas dependências.** Só `golang.org/x/sys` (mantida pelo time do Go) e
  `go.yaml.in/yaml/v3` (mantida pela organização YAML). Toda dependência nova
  precisa ser discutida antes.

## Cadeia de distribuição

- O CI roda `go vet`, os testes com o detector de corrida e o `govulncheck`
  (vulnerabilidades conhecidas no código e nas dependências) em todo push e pull
  request.
- As GitHub Actions são fixadas por hash de commit e atualizadas pelo Dependabot.
- Cada release publica um `SHA256SUMS` e uma atestação de procedência dos
  executáveis. Para conferir um arquivo baixado:

  ```sh
  gh attestation verify disknexus_0.1.0_linux_amd64 --repo t1lt45/disknexus
  ```
