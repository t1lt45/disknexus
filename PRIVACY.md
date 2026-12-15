# Privacidade e LGPD

## O que o DiskNexus trata

- Lê **nomes, caminhos e tamanhos** de arquivos e pastas do local que você
  escolher. O conteúdo dos arquivos nunca é aberto.
- Tudo acontece **no seu computador**. O programa não tem código de rede, não
  envia telemetria, não verifica atualizações e não pede conta.
- Nada fica guardado depois que ele termina, a não ser o relatório que você
  pedir para salvar com `-o`.

O projeto e seus mantenedores **não recebem nenhum dado** de quem usa a
ferramenta.

## Quem é responsável pelos dados

Nomes de arquivos e pastas podem ser dados pessoais: `C:\Users\maria`,
`exame_joao_silva.pdf`. Por isso vale separar dois cenários.

**Uso pessoal.** Analisar o seu próprio computador, para fins particulares, está
fora do alcance da LGPD (art. 4º, I, da Lei 13.709/2018).

**Empresas e servidores.** Quando uma organização analisa computadores ou
servidores com arquivos de outras pessoas, ela é a controladora desse
tratamento e deve:

- ter uma base legal (art. 7º), como o legítimo interesse na administração da
  infraestrutura, e registrar essa decisão;
- analisar só o necessário (art. 6º, III): prefira a pasta ou o disco que
  precisa ser investigado em vez do servidor inteiro;
- informar as pessoas afetadas, conforme a política interna (art. 6º, VI);
- proteger os relatórios (art. 46): acesso restrito, armazenamento seguro e
  exclusão quando não forem mais necessários.

## Recursos que ajudam

- `-anonymize` troca os nomes de usuário nos caminhos por `<usuario>`
  (`C:\Users\<usuario>\Downloads`). Nomes de arquivos e de outras pastas
  continuam aparecendo: revise o relatório antes de compartilhar.
- Relatórios salvos com `-o` são criados com permissão só para o dono no Linux
  e no macOS (0600) e nunca substituem um arquivo existente sem `-force`.
- O formato JSON permite filtrar o relatório antes de enviá-lo a outra
  ferramenta.

## Ao pedir ajuda em uma issue

Se for colar um relatório em uma issue pública, gere-o com `-anonymize` e revise
nomes de arquivos e pastas antes de publicar.

---

Este texto explica como a ferramenta funciona e não é aconselhamento jurídico.
