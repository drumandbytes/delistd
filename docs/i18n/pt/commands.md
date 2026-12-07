<!-- description: Todos os comandos, opções e chaves de config.yaml do Delistd: envio de pedidos de remoção, monitorização da caixa de entrada e execução da interface web local. -->

# Comandos e configuração

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Comandos

Todos os comandos, exceto `profile`, `add-broker` e `list-brokers`, aceitam um `--profile <id>` global; omita-o com um só perfil, e passa a ser obrigatório quando existem vários ([multi-profile.md](multi-profile.md)). `--config <path>` e `--brokers <path>` também são globais.

| Comando | O que faz |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | A interface web (o que o duplo clique no binário executa). `--listen` e `--allowed-hosts` destinam-se a contentores e LAN ([docker.md](docker.md)) |
| `init` | Configuração interativa |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Envia pedidos de remoção; `--manual` percorre a lista para que envie cada um pessoalmente |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Gera os emails, para a saída padrão ou um `.eml` por broker |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Regista um pedido enviado manualmente |
| `monitor [--days 7] [--watch] [--reclassify]` | Analisa a caixa de entrada à procura de respostas; `--reclassify` volta a executar o classificador sobre todas as respostas guardadas |
| `status [--limit 50]` / `pipeline` | Histórico e estatísticas; que brokers precisam de acompanhamento |
| `confirm` / `fill` | Clica nas ligações de confirmação dos emails dos brokers; preenche formulários de opt-out com um navegador. `DELISTD_CHROME_URL=http://host:9222` liga-se a um Chrome existente ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Relatório de provas para uma queixa à autoridade de proteção de dados (DPA) ou ao noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Redige uma queixa ao abrigo do artigo 77.º do RGPD por cada responsável pelo tratamento com o prazo ultrapassado (ou pelos indicados), na língua da autoridade (24 línguas; `--lang en` força o inglês). Ficheiros de texto, modo 0600; apenas autoridades do RGPD/RGPD do Reino Unido |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | A lista de brokers, sem os brokers que só tratam outros países que não o do seu perfil |
| `add-broker` | Acrescenta um broker seu |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Corrige o registo quando um email foi devolvido; encontra e limpa endereços devolvidos |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | Verificação de MX e de disponibilidade do site; `--fix` limpa domínios de email inativos |
| `validate-brokers [file]` | Verificação estrutural (ids, nomes, regiões, emails, URLs; saída diferente de zero em caso de problema); sem argumento, verifica ambas as listas integradas |
| `update-brokers [--check]` | Obtém a lista mais recente (condicional; escreve `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Ciclo autónomo: envia o que estiver pendente para todos os perfis e depois analisa as caixas de entrada |
| `schedule install\|remove\|status` | Faz com que o launchd ou o systemd execute `auto --once` a cada 6 horas |
| `passphrase set\|clear` | Barreira adicional para as palavras-passe de correio guardadas ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Perfis com nome |
| `oauth login [--client-id ID] [--email ADDRESS]` | Inicia sessão no Outlook.com com um código de dispositivo e guarda-o como conta de envio e de caixa de entrada ([outlook.md](outlook.md)); requer uma configuração existente. Usa a aplicação Microsoft partilhada do Delistd, a menos que `--client-id`, um `client_id` da configuração ou `DELISTD_OAUTH_CLIENT_ID` indiquem outra |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Servidor MCP local sobre stdio (experimental); aprova ou lista lotes do agente ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Mantenedor: escreve os dados a partir dos quais o website constrói as suas páginas de guias |

**Lista de brokers.** Está incorporada no binário. Para `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` e `serve` a ordem é: `--brokers <path>`, depois `options.broker_file`, depois `options.broker_list: verified` (a lista mais pequena, proveniente de registos, `data/brokers-verified.yaml`), depois `~/.delistd/brokers.yaml` (proveniente de `update-brokers`), depois a lista completa incorporada. `send --list full|verified` substitui `options.broker_list` numa execução. Os outros comandos (`audit-brokers`, `guides`, `list-brokers`) usam sempre a lista completa. `add-broker` e `cleanup-bounces` editam `./data/brokers.yaml` num checkout do código-fonte (ou o ficheiro `--brokers`); uma cópia instalada escreve as suas entradas em `~/.delistd/brokers.local.yaml`, fundido sobre a lista em uso (mesmo id: prevalece a sua) e nunca alterado por `update-brokers`. Um `cleanup-bounces --remove` numa instalação (e o Clear da interface web) regista apenas o endereço devolvido, em `~/.delistd/dead-emails.yaml`: qualquer broker cujo email atual conste dele é carregado com o email limpo e uma nota datada, e o resto da entrada continua a acompanhar as atualizações da lista; se uma lista posterior atribuir a esse broker um novo endereço, o novo é usado. As versões anteriores copiavam toda a entrada limpa para `brokers.local.yaml`; o carregamento da lista converte essas cópias não alteradas em entradas de `dead-emails.yaml` e deixa intacto tudo o que tenha editado.

**Opções de seleção.** `--region` e `--category` repetem-se ou aceitam vírgulas em `send`, `draft`, `mark-sent`, `list-brokers` e `audit-brokers` (os valores combinam-se com OU dentro de uma opção e com E entre opções); `send` aceita também `--broker` e `--exclude`. `--status eligible` (o predefinido) significa nunca enviado, falhado, ou último sucesso há pelo menos 25 dias.

**Automatização.** `auto --once` executa um ciclo; sem ele, `auto` repete a cada `--every` (mínimo 1h) em primeiro plano e recusa-se a arrancar enquanto a tarefa do SO estiver instalada. `schedule install` escreve um agente launchd (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, saída em `auto.log` junto da configuração) ou um temporizador de utilizador systemd (`delistd-auto.timer`, saída no journal) que executa `auto --once --config <abs path>` às 00:07, 06:07, 12:07 e 18:07; as execuções perdidas correm ao retomar. É a cada 6 horas, e não diariamente, porque `daily_send_limit` é uma janela móvel de 24 h: uma execução exatamente 24 h depois encontraria o limite ainda esgotado. Todos os modos partilham o `auto.lock` na pasta de configuração, pelo que os ciclos nunca se sobrepõem, e escrevem o último resultado em `auto-state.json` (apresentado por `schedule status`).

O cartão Settings → Automation da interface web faz o mesmo sem um terminal: instalar ou remover a tarefa do SO, ativar o agendador interno da aplicação (`schedule.enabled`: enquanto o `serve` estiver aberto, executa `auto --once` como processo filho a cada 6 horas) ou executar um ciclo agora. Abrange todos os perfis. O "Send all" recusa-se enquanto um ciclo detiver o bloqueio, e uma tarefa suspensa pelo limite diário e retomada no arranque ignora os brokers a quem foi enviado algo desde a suspensão.

**Equivalentes na interface web.** `export` é History → Export evidence; `complaint` é History → Complaint letters (um .zip, mesmas regras de idioma); `mark-bounced` é a ligação "bounced?" junto a um estado Sent em Brokers; `update-brokers` é Settings → Broker List (recarrega também a lista do servidor em execução); `add-broker` é Brokers → + Add broker. A manutenção da lista partilhada (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) e a automatização do navegador (`fill`, `confirm`) permanecem apenas na CLI. O mapeamento completo: [ui-cli-parity.md](ui-cli-parity.md).

## Configuração

O `delistd mcp` partilha a configuração, a lista de brokers, os perfis e o histórico da interface web; os lotes só começam depois de os aprovar ([mcp.md](mcp.md)). É experimental e está fora do contrato de estabilidade ([stability.md](stability.md)).

A configuração do utilizador é guardada em `~/.delistd/config.yaml` (veja `config.example.yaml` para o esquema completo). Secções principais:

- `profiles`: uma entrada por pessoa: `id` (estável, guardado no histórico, `default` para o que o `delistd init` cria) + nome/morada/email + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` para apanhar registos indexados sob identidades antigas (editáveis em `delistd init` / `delistd profile edit` e no formulário de perfil da web, um por linha). Cada entrada pode definir o seu próprio `mail.email`/`mail.inbox` para enviar/monitorizar através de uma conta dedicada em vez dos blocos partilhados abaixo; veja [multi-profile.md](multi-profile.md). `passphrase_protected` (nível superior) é definido por `delistd passphrase set` e marca as palavras-passe de correio como protegidas por frase-passe. `country` é um código ISO 3166-1 alpha-2 (`init` e o formulário web aceitam um nome e guardam o código). Uma configuração 1.x (bloco `profile:` de nível superior, país em texto livre, `email.provider`) é migrada no primeiro carregamento e o original é guardado com as palavras-passe apagadas
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). O TLS está ativo por predefinição: porta 465 = TLS implícito, qualquer outra porta = STARTTLS obrigatório; `use_tls: false` só é aceite sem nome de utilizador (um relay local). Os anfitriões loopback (Proton Mail Bridge) ignoram a verificação de certificado. `provider:` é opcional (só `smtp` é aceite). As predefinições de configuração encontram-se em `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic`, ou `custom` para usar o seu próprio texto `custom_template`: modelo Go com os campos integrados, primeira linha opcional `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (caminho para a sua própria lista), `regions`, `excluded_brokers`, `excluded_categories` (ignora todos os brokers de uma categoria, p. ex. `requires-id`), `send_mode` (`manual` = o Delistd nunca envia; gere com `draft` / `send --manual`, registe com `mark-sent`; não é necessário bloco `email:`)
- `email.smtp` / `inbox` aceitam também `auth: oauth2` e `client_id` para o Outlook.com, escritos por `delistd oauth login` (o refresh token é guardado, cifrado, em `password`). Veja [outlook.md](outlook.md)
- `inbox`: definições IMAP (`provider` = um id de predefinição que preenche `server`/`port`, ou defina-os diretamente; 993 = TLS, outras portas = STARTTLS), para `monitor`/`pipeline`/a análise da caixa de entrada da interface web. Partilhada por predefinição por todos os perfis que não definam o seu próprio `mail.inbox` (veja [multi-profile.md](multi-profile.md#caixa-de-entrada-partilhada)); `monitor` analisa todas as caixas de entrada distintas numa só execução, a análise/reanálise da interface web apenas a caixa do perfil ativo
- `pipeline`: definições de automatização do navegador para `fill`
- `schedule`: `enabled: true` faz com que um `delistd serve` em execução corra um ciclo automático a cada 6 horas (a alternativa interna da aplicação quando a tarefa do SO de `schedule install` não está configurada; ignorada enquanto esta existir). Também se define no cartão Settings → Automation da interface web
