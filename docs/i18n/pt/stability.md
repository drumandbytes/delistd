<!-- description: O que o versionamento semântico do Delistd promete: a configuração, a CLI, os dados e os formatos que não se quebrarão dentro de uma versão principal. -->

# Estabilidade e versionamento

O Delistd segue o [versionamento semântico](https://semver.org/). Uma alteração que possa quebrar uma configuração em funcionamento exige uma nova versão principal; as novas funcionalidades chegam em versões menores, e as correções e atualizações da lista de corretores de dados (data brokers) em versões de correção.

Esta página define o que conta como "uma configuração em funcionamento".

## Estável: não se quebra dentro de uma versão principal

- **`config.yaml`**: todas as chaves do esquema em [configuration.md](configuration.md#every-key) e [commands.md](commands.md#configuração), incluindo `social.*`, `inbox.account_replies` e `options.no_local_law`. Uma configuração que funcione na 4.0 continua a carregar-se e a comportar-se da mesma forma em todas as 4.x. As novas chaves são opcionais e assumem por predefinição o comportamento anterior; `inbox.auth_server_id` é uma dessas chaves aditivas. Os formatos mais antigos continuam a carregar-se e são reescritos na forma atual na gravação seguinte:
  - `email.provider` já não é lido; desaparece na gravação seguinte
  - `smtp.use_tls` pode ser definido explicitamente
  - as chaves removidas, como `pipeline.auto_confirm`, são ignoradas
- **Comandos e opções da CLI** apresentados por `delistd --help` e `delistd <command> --help`:
  - Os nomes, os argumentos e o significado mantêm-se.
  - Códigos de saída: 0 significa sucesso e diferente de zero significa falha. Duas opções usam-nos deliberadamente: `delistd update --check` sai com 1 quando há uma atualização disponível, e `audit-brokers --fail-on-dead` sai com um valor diferente de zero quando um corretor está inativo. `fill` e `confirm` saem com valor diferente de zero quando todos os itens de uma execução falharam, e `delistd update` sai com valor diferente de zero quando recusa uma lista em que mais de 20% das entradas tenham mudado o e-mail, o `opt_out_url`, os domínios do site ou o id (`--force` aplica-a).
  - Uma opção descontinuada continua a funcionar, com um aviso de obsolescência, até à versão principal seguinte. (`monitor --once` foi descontinuada na 1.x e removida na 2.0; `auto --once` é uma opção diferente e atual.)
- **`history.db`**: as atualizações migram automaticamente na primeira execução, sem qualquer passo manual. As colunas só são acrescentadas; `broker_responses.reviewed`, `broker_responses.unverified` e `removal_requests.minimal` (0 nas linhas anteriores à sua existência) são acrescentos desse tipo. Reverter para uma versão mais antiga após uma atualização não é suportado.
- **Formato do `brokers.yaml`** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` e os opcionais `countries`, `language` e `search_url`): o `delistd update` em qualquer versão 3.x obtém a lista atual a partir de `main`, pelo que o formato só pode ganhar campos opcionais. Um `id` corresponde a `[A-Za-z0-9][A-Za-z0-9._-]*` (os que vêm incluídos estão em minúsculas); o nome do ficheiro de rascunho e de captura de ecrã de um id com maiúsculas é o id em minúsculas mais um hash curto. As suas próprias listas em `options.broker_file` continuam válidas. `delistd update` instala apenas versões assinadas das listas; com `--url`, também aceita um `brokers.yaml` não assinado à sua escolha.
- **Nomes dos campos de `delistd export --format json`**: podem ser acrescentados campos, nunca renomeados nem removidos. As ferramentas que processam o relatório de provas podem contar com eles. A 1.3 acrescentou `pipeline_set_by` e a resposta e o valor de pipeline `no_data_held`; cada pedido inclui `minimal` (se a carta foi enviada com `minimal_details`; false nas linhas mais antigas); os consumidores devem ignorar valores que não conheçam.
- **`delistd mcp`**: os nomes, argumentos e resultados das ferramentas e os subcomandos `approve`/`pending`. Podem ser acrescentadas novas ferramentas, argumentos opcionais e campos de resultado.

## Não abrangido: pode mudar em qualquer versão

- A interface web: as suas páginas, rotas, endpoints HTMX e disposição. É uma interface local, não uma API.
- A saída da CLI legível por humanos: tabelas, emojis e formulações. Use `export --format json` para tudo o que seja lido por máquinas.
- A formulação das cartas de pedido de remoção e de reclamação e das suas traduções, e o texto traduzido da interface web. É melhorada à medida que as respostas dos corretores nos ensinam o que funciona.
- O conteúdo das listas de corretores, de `data/social.yaml` (a lista de verificação de eliminação de contas), de `data/authorities.yaml` e das predefinições de fornecedores de correio na configuração. As predefinições apenas preenchem campos, pelo que uma predefinição alterada nunca modifica uma configuração guardada.
- Os comandos ocultos, como `guides`, o gerador de páginas do website do projeto.
- Os pacotes Go em `internal/`. O Delistd é um programa, não uma biblioteca.

## Removido na 4.0

[upgrading-to-4.0.md](upgrading-to-4.0.md) indica o que a 4.0 removeu e o que é preciso alterar.

## A mudança de nome de Eraser para Delistd

O projeto mudou de nome de Eraser para Delistd na 2.3. Todos os nomes antigos continuaram a funcionar durante a 2.x. A 3.0 removeu o comando `eraser`, as variáveis de ambiente `ERASER_*` e a etiqueta de imagem `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) lista o que alterar. Mantêm-se dois redirecionamentos: `eraser.drumandbytes.dev` para `delistd.dev` (caminho preservado) e o cask Homebrew `eraser`, que o tap renomeia para `delistd`.

O antigo caminho de módulo Go `github.com/drumandbytes/eraser/cmd/eraser@latest` nunca funcionou para a 2.x (o Go ignora as etiquetas v2+ sem um sufixo de módulo `/v2`) e, sob o caminho antigo, instalava discretamente a v1.8.0. Use `@main`, o Homebrew, o Docker ou uma transferência de uma release. Não existe redirecionamento para caminhos de módulos Go.

O que mudou de nome e como as configurações existentes transitam está em [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
