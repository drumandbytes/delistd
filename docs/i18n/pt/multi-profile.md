<!-- description: Envie e acompanhe pedidos de remoção para mais de uma pessoa a partir de uma única instalação do Delistd, com histórico totalmente separado por perfil. -->

# Vários perfis

Uma instalação pode enviar e acompanhar pedidos de remoção para mais de uma identidade (um cônjuge, um familiar) a partir da mesma configuração, lista de corretores de dados (data brokers) e caixa de entrada, mantendo separados o histórico, o estado do pipeline e as tarefas de envio de cada perfil. A maioria das instalações só precisa do perfil que o `delistd init` cria; tudo o que se segue passa a importar quando executa `delistd profile add`.

Uma instalação com um só perfil não precisa de alterações. O `config.Load` move um bloco `profile:` de nível superior antigo (anterior à 0.11) para `profiles:` como `id: default` e guarda o original como `config.yaml.1x.bak`. No histórico, foi acrescentada uma coluna `profile_id TEXT NOT NULL DEFAULT 'default'` a `removal_requests`, `broker_responses` e `pending_tasks`, que preenche retroativamente todas as linhas antigas; `TestMigrationBackfillsExistingRowsToDefaultProfile` verifica-o.

## Configuração

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` é a lista resolvida (um `default` vazio antes da configuração); `PrimaryProfile()` é a entrada `default`, ou então a primeira, e é a que o `init` edita.
- `GetProfile(id)` resolve um: um `id` vazio com um só perfil é esse perfil, um `id` vazio com vários é um erro que lista os IDs (é por isso que `--profile` é "obrigatório se ambíguo"), e um `id` não vazio corresponde sem distinguir maiúsculas de minúsculas ou dá erro.
- `Validate()` verifica todos os perfis (IDs únicos sem distinção de maiúsculas, nome e e-mail obrigatórios).

O código está em `internal/config/profiles.go` e `mail.go`.

### Contas de e-mail por perfil

Por predefinição, todos os perfis partilham os blocos `email:` (SMTP) e `inbox:` (IMAP) de nível superior. Um perfil pode definir antes o seu próprio bloco `mail:`, para que os pedidos de cada pessoa não se acumulem num único endereço, o que reduz os limites de envio por corretor e facilita a atribuição das respostas ([#75](https://github.com/drumandbytes/delistd/issues/75)):

```yaml
profiles:
  - id: spouse
    first_name: ...
    mail:
      email:               # replaces the shared email: block for this profile's sends
        from: spouse@example.org
        smtp: { host: smtp.fastmail.com, port: 465, username: spouse@example.org, password: app-password }
      inbox:               # replaces the shared inbox: block for this profile's replies
        enabled: true
        provider: fastmail # a preset id fills server and port, or set them directly
        email: spouse@example.org
        password: app-password
```

Qualquer dos campos é opcional: um perfil pode enviar a partir da sua própria conta e continuar a partilhar a caixa de entrada predefinida, ou o inverso. Os fornecedores só de envio (Amazon SES) recebem apenas `email`, pelo que as respostas recorrem à caixa de entrada partilhada.

`EmailForProfile(p)` e `InboxForProfile(p)` devolvem a conta efetiva (a substituição, ou então o bloco partilhado); todos os caminhos de envio passam por `EmailForProfile`. `ConfiguredInboxes()` lista todas as caixas de entrada ativas distintas entre perfis, sem duplicados por endereço: `delistd monitor` analisa cada uma (em simultâneo apenas com `--watch`; cada caixa de entrada tem um tempo limite de análise de 5 minutos), enquanto a análise, a reanálise e a reclassificação da interface web abrangem apenas a caixa de entrada do perfil ativo, pelo que deve executar `monitor` para todas. `delistd profile add|edit` e os formulários de perfil da web (`partials/mail-account.html`, `mailform.go`) definem a substituição com as mesmas predefinições da configuração.

## Âmbito do histórico

Quase todos os métodos de `history.Store` recebem um `profileID` e filtram por ele. Um é deliberadamente global, `GetAllBrokerResponses`, porque atua sobre a única caixa de entrada partilhada.

**Caixa de entrada partilhada.** Uma caixa de correio partilhada por vários perfis contém em conjunto todas as suas respostas, pelo que uma resposta é atribuída ao perfil que realmente enviou o e-mail a esse corretor, e não ao perfil que estiver ativo na sessão que faz a análise. `Store.ResolveProfileForReply(brokerID, refs)` procura primeiro a linha de `removal_requests` cujo `Message-ID` a resposta cita (`In-Reply-To` e depois `References`, sem distinguir maiúsculas de minúsculas e ignorando os parênteses angulares). Só quando nenhuma corresponde recorre a `ResolveProfileForBroker`, o pedido mais recente a esse corretor entre todos os perfis (depois `default`). `inbox.RecordReply` chama-o por cada e-mail antes de guardar a resposta classificada. Dois perfis que escreveram ao mesmo corretor recebem assim cada um a sua resposta, quando esta cita a respetiva mensagem.

**Limite diário partilhado.** O limite de envio do fornecedor pertence à conta, por isso `options.daily_send_limit` é contado por caixa de correio: `Config.MailboxProfileIDs` lista todos os perfis que enviam pelo mesmo host SMTP e nome de utilizador (sem distinguir maiúsculas de minúsculas), e o `send` conta as últimas 24 horas de envios de todos eles. Um perfil com a sua própria conta `mail.email` conta apenas consigo. Os e-mails de eliminação de conta contam para o mesmo total. Os perfis que partilham uma conta partilham, portanto, um limite, e não um cada.

## CLI

A opção global `--profile <id>` passa por `resolveProfile(cfg)` e aplica-se a `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` e `mark-sent`. `profile list|add|edit|remove` gerem as entradas. Voltar a executar `init` numa configuração existente mantém os perfis acrescentados com `profile add` e mantém uma entrada `default` sincronizada com os campos que acabou de reintroduzir.

## Interface web

- O perfil ativo é um cookie simples, `delistd_profile`, e não o `SessionStore`, que existe apenas para o assistente de configuração. `Server.activeProfile(r)` valida-o em relação aos perfis configurados e recorre ao primeiro.
- `POST /api/profile` (`handleAPISwitchProfile`) valida `profile_id`, define o cookie e redireciona para um valor `redirect` da mesma origem.
- Os dados do modelo de cada página incluem `Profiles`, `ActiveProfile` e `CurrentPath`, para que a navegação possa apresentar o seletor (um `<select>` de submissão automática, mostrado apenas com mais de um perfil) sem que cada handler o tenha de ligar.
- As tarefas de envio transportam `ProfileID`, e `JobManager.GetActive(profileID)` e `CreateIfNoActive(total, profileID)` são limitados ao perfil, pelo que dois perfis podem enviar ao mesmo tempo sem um conflito de "tarefa já ativa".

## Acrescentar um caminho de dados por perfil

Um novo método de `history.Store` ou um novo caminho web ou CLI que toque em dados específicos do utilizador recebe um `profileID` e filtra por ele, como os existentes. Se os dados provierem da caixa de entrada partilhada, resolva o proprietário com `ResolveProfileForBroker` em vez de usar o perfil ativo.
