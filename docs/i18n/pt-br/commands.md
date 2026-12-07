<!-- description: Todos os comandos, opções e chaves de config.yaml do Delistd: envio de pedidos de remoção, monitoramento da caixa de entrada e execução da interface web local. -->

# Comandos e configuração

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Comandos

Todos os comandos, exceto `profile`, `add-broker` e `list-brokers`, aceitam um `--profile <id>` global; omita-o com um só perfil, e ele passa a ser obrigatório quando existem vários ([multi-profile.md](multi-profile.md)). `--config <path>` e `--brokers <path>` também são globais.

| Comando | O que faz |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | A interface web (o que o duplo clique no binário executa). `--listen` e `--allowed-hosts` são para contêineres e LAN ([docker.md](docker.md)) |
| `init` | Configuração interativa |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Envia pedidos de remoção; `--manual` percorre a lista para que você envie cada um pessoalmente |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Gera os e-mails, na saída padrão ou em um `.eml` por broker |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Registra um pedido enviado manualmente |
| `monitor [--days 7] [--watch] [--reclassify]` | Analisa a caixa de entrada em busca de respostas; `--reclassify` executa o classificador de novo sobre todas as respostas salvas |
| `status [--limit 50]` / `pipeline` | Histórico e estatísticas; quais brokers precisam de acompanhamento |
| `confirm` / `fill` | Clica nos links de confirmação dos e-mails dos brokers; preenche formulários de opt-out com um navegador. `DELISTD_CHROME_URL=http://host:9222` conecta a um Chrome existente ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Relatório de provas para uma reclamação à autoridade de proteção de dados (DPA) ou ao noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Redige uma reclamação com base no artigo 77 do RGPD para cada controlador com o prazo vencido (ou para os indicados), no idioma da autoridade (24 idiomas; `--lang en` força o inglês). Arquivos de texto, modo 0600; apenas autoridades do RGPD/RGPD do Reino Unido |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | A lista de brokers, sem os brokers que só tratam de países diferentes do seu perfil |
| `add-broker` | Acrescenta um broker seu |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Corrige o registro quando um e-mail foi devolvido; encontra e limpa endereços devolvidos |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | Verificação de MX e de disponibilidade do site; `--fix` limpa domínios de e-mail inativos |
| `validate-brokers [file]` | Verificação estrutural (ids, nomes, regiões, e-mails, URLs; saída diferente de zero em caso de problema); sem argumento, verifica as duas listas integradas |
| `update-brokers [--check]` | Baixa a lista mais recente (condicional; grava `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Ciclo autônomo: envia o que estiver pendente para todos os perfis e depois analisa as caixas de entrada |
| `schedule install\|remove\|status` | Faz o launchd ou o systemd executar `auto --once` a cada 6 horas |
| `passphrase set\|clear` | Barreira adicional para as senhas de e-mail salvas ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Perfis com nome |
| `oauth login [--client-id ID] [--email ADDRESS]` | Faz login no Outlook.com com um código de dispositivo e salva como conta de envio e de caixa de entrada ([outlook.md](outlook.md)); requer uma configuração existente. Usa o app Microsoft compartilhado do Delistd, a menos que `--client-id`, um `client_id` da configuração ou `DELISTD_OAUTH_CLIENT_ID` indiquem outro |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Servidor MCP local sobre stdio (experimental); aprova ou lista lotes do agente ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Mantenedor: grava os dados a partir dos quais o site constrói suas páginas de guias |

**Lista de brokers.** Ela vem embutida no binário. Para `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` e `serve` a ordem é: `--brokers <path>`, depois `options.broker_file`, depois `options.broker_list: verified` (a lista menor, proveniente de registros, `data/brokers-verified.yaml`), depois `~/.delistd/brokers.yaml` (proveniente de `update-brokers`), depois a lista completa embutida. `send --list full|verified` substitui `options.broker_list` em uma execução. Os outros comandos (`audit-brokers`, `guides`, `list-brokers`) usam sempre a lista completa. `add-broker` e `cleanup-bounces` editam `./data/brokers.yaml` em um checkout do código-fonte (ou o arquivo `--brokers`); uma cópia instalada grava as suas entradas em `~/.delistd/brokers.local.yaml`, mesclado sobre a lista em uso (mesmo id: a sua prevalece) e nunca alterado por `update-brokers`. Um `cleanup-bounces --remove` em uma instalação (e o Clear da interface web) registra apenas o endereço devolvido, em `~/.delistd/dead-emails.yaml`: qualquer broker cujo e-mail atual conste nele é carregado com o e-mail limpo e uma nota datada, e o restante da entrada continua acompanhando as atualizações da lista; se uma lista posterior atribuir a esse broker um novo endereço, o novo é usado. As versões anteriores copiavam toda a entrada limpa para `brokers.local.yaml`; o carregamento da lista converte essas cópias não alteradas em entradas de `dead-emails.yaml` e deixa intacto tudo o que você tenha editado.

**Opções de seleção.** `--region` e `--category` podem ser repetidas ou aceitam vírgulas em `send`, `draft`, `mark-sent`, `list-brokers` e `audit-brokers` (os valores se combinam com OU dentro de uma opção e com E entre opções); `send` aceita também `--broker` e `--exclude`. `--status eligible` (o padrão) significa nunca enviado, com falha, ou último sucesso há pelo menos 25 dias.

**Automação.** `auto --once` executa um ciclo; sem ele, `auto` se repete a cada `--every` (mínimo 1h) em primeiro plano e se recusa a iniciar enquanto a tarefa do SO estiver instalada. `schedule install` grava um agente launchd (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, saída em `auto.log` junto à configuração) ou um timer de usuário do systemd (`delistd-auto.timer`, saída no journal) que executa `auto --once --config <abs path>` às 00:07, 06:07, 12:07 e 18:07; as execuções perdidas rodam ao retomar. É a cada 6 horas, e não diariamente, porque `daily_send_limit` é uma janela móvel de 24 h: uma execução exatamente 24 h depois encontraria o limite ainda esgotado. Todos os modos compartilham o `auto.lock` na pasta de configuração, de modo que os ciclos nunca se sobrepõem, e gravam o último resultado em `auto-state.json` (exibido por `schedule status`).

O cartão Settings → Automation da interface web faz o mesmo sem um terminal: instalar ou remover a tarefa do SO, ativar o agendador interno do app (`schedule.enabled`: enquanto o `serve` estiver aberto, executa `auto --once` como processo filho a cada 6 horas) ou executar um ciclo agora. Abrange todos os perfis. O "Send all" se recusa enquanto um ciclo detiver o bloqueio, e uma tarefa suspensa pelo limite diário e retomada na inicialização ignora os brokers para os quais algo foi enviado desde a suspensão.

**Equivalentes na interface web.** `export` é History → Export evidence; `complaint` é History → Complaint letters (um .zip, mesmas regras de idioma); `mark-bounced` é o link "bounced?" junto a um estado Sent em Brokers; `update-brokers` é Settings → Broker List (recarrega também a lista do servidor em execução); `add-broker` é Brokers → + Add broker. A manutenção da lista compartilhada (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) e a automação do navegador (`fill`, `confirm`) permanecem apenas na CLI. O mapeamento completo: [ui-cli-parity.md](ui-cli-parity.md).

## Configuração

O `delistd mcp` compartilha a configuração, a lista de brokers, os perfis e o histórico da interface web; os lotes só começam depois que você os aprova ([mcp.md](mcp.md)). É experimental e está fora do contrato de estabilidade ([stability.md](stability.md)).

A configuração do usuário é salva em `~/.delistd/config.yaml` (veja `config.example.yaml` para o esquema completo). Seções principais:

- `profiles`: uma entrada por pessoa: `id` (estável, salvo no histórico, `default` para o que o `delistd init` cria) + nome/endereço/e-mail + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` para pegar registros indexados sob identidades antigas (editáveis em `delistd init` / `delistd profile edit` e no formulário de perfil da web, um por linha). Cada entrada pode definir seu próprio `mail.email`/`mail.inbox` para enviar/monitorar por meio de uma conta dedicada em vez dos blocos compartilhados abaixo; veja [multi-profile.md](multi-profile.md). `passphrase_protected` (nível superior) é definido por `delistd passphrase set` e marca as senhas de e-mail como protegidas por frase secreta. `country` é um código ISO 3166-1 alpha-2 (`init` e o formulário web aceitam um nome e salvam o código). Uma configuração 1.x (bloco `profile:` de nível superior, país em texto livre, `email.provider`) é migrada no primeiro carregamento e o original é salvo com as senhas apagadas
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). O TLS fica ativo por padrão: porta 465 = TLS implícito, qualquer outra porta = STARTTLS obrigatório; `use_tls: false` só é aceito sem nome de usuário (um relay local). Os hosts loopback (Proton Mail Bridge) ignoram a verificação de certificado. `provider:` é opcional (só `smtp` é aceito). As predefinições de configuração ficam em `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic`, ou `custom` para usar o seu próprio texto `custom_template`: modelo Go com os campos integrados, primeira linha opcional `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (caminho para a sua própria lista), `regions`, `excluded_brokers`, `excluded_categories` (ignora todos os brokers de uma categoria, p. ex. `requires-id`), `send_mode` (`manual` = o Delistd nunca envia; gerencie com `draft` / `send --manual`, registre com `mark-sent`; não é necessário bloco `email:`)
- `email.smtp` / `inbox` aceitam também `auth: oauth2` e `client_id` para o Outlook.com, gravados por `delistd oauth login` (o refresh token é salvo, criptografado, em `password`). Veja [outlook.md](outlook.md)
- `inbox`: configurações IMAP (`provider` = um id de predefinição que preenche `server`/`port`, ou defina-os diretamente; 993 = TLS, outras portas = STARTTLS), para `monitor`/`pipeline`/a análise da caixa de entrada da interface web. Compartilhada por padrão por todos os perfis que não definam seu próprio `mail.inbox` (veja [multi-profile.md](multi-profile.md#caixa-de-entrada-compartilhada)); `monitor` analisa todas as caixas de entrada distintas em uma só execução, a análise/reanálise da interface web apenas a caixa do perfil ativo
- `pipeline`: configurações de automação do navegador para `fill`
- `schedule`: `enabled: true` faz um `delistd serve` em execução rodar um ciclo automático a cada 6 horas (a alternativa interna do app quando a tarefa do SO de `schedule install` não está configurada; ignorada enquanto esta existir). Também se define no cartão Settings → Automation da interface web
