<!-- description: Como tratar as respostas dos data brokers aos seus pedidos de remoção: confirmações, verificações de identidade, recusas e o que o Delistd classifica automaticamente. -->

# Tratando as respostas dos brokers

O que fazer quando um data broker responde a um pedido de remoção. A maioria das respostas não exige
alterações no repositório; as que exigem são fatos no nível do broker, registrados em `data/brokers.yaml`.

## Como as respostas chegam até você

As respostas chegam à caixa de correio a partir da qual você enviou. O `delistd monitor` busca
por IMAP o e-mail de domínios de brokers, classifica cada mensagem (`internal/inbox/classify.go`) e grava
as linhas do histórico e do pipeline; o `delistd pipeline` mostra o que ainda precisa de intervenção humana.
Ler a caixa de entrada à mão é o mesmo trabalho, sem as gravações no banco de dados.

O estado de cada pedido (enviado, reconhecido, confirmado, em atraso) vive na sua caixa de correio e no
histórico SQLite; não neste repositório. Apenas os fatos sobre o *próprio broker* vão para
`data/brokers.yaml`. Veja [EU-NOTES.md](../EU-NOTES.md) para saber por que não existe aqui
um arquivo de estado de revisão.

**Remetentes não verificados.** O cabeçalho `From` pode ser forjado, então uma resposta que pareça de sucesso ou de "sem dados" só é considerada confiável quando o servidor receptor atestou o remetente (`dmarc=pass`, ou `dkim=pass` para o domínio do remetente) ou quando a resposta cita o `Message-ID` de um e-mail que o Delistd enviou a esse broker. Caso contrário, ela fica retida: salva como "Requer revisão", com a confiança limitada a 0,5 e sem alteração no status do pedido; a página "Fluxo" a mostra para você ler. O cabeçalho `Authentication-Results` só é considerado quando o authserv-id dele corresponde ao domínio do host da caixa de entrada, a um provedor conhecido ou a `inbox.auth_server_id`, e o DKIM tem de estar assinado pelo domínio do remetente (`header.d`; `header.i` apenas como alternativa; alinhamento relaxado). E-mail sem cabeçalho confiável conta como não verificado, não como forjado. "Marcar como revisado" remove a sinalização e, em uma resposta de sucesso ou de sem dados, aplica o status; uma resposta revisada não volta a ser sinalizada por uma nova análise nem por `monitor --reclassify`. Os avisos de devolução passam pela mesma verificação, e uma devolução que cite um `Message-ID` enviado pelo Delistd também conta como verificada; qualquer outra, referente a um endereço de broker real, é informada como não verificada e só é limpa com `bounces clear --include-unverified`. A página da resposta e o comando `delistd pipeline replies` informam por que o remetente não foi verificado.

**Definindo você mesmo o tipo de uma resposta.** Quando o classificador não consegue entender o que uma resposta significa ("We do not hold any personal data about you", "The data related to the details you provided has been deleted"), abra-a a partir de "Requer revisão" e use "Defina o tipo você mesmo" na página de revisão: concluído, sem dados, formulário necessário, confirmação necessária ou rejeitado. O tipo é salvo com confiança total, as sinalizações são removidas, uma nova análise ou `delistd monitor --reclassify` não mexe nela, e o pedido mais recente ao broker passa para a etapa correspondente, como se a resposta tivesse chegado classificada assim (uma resposta mais antiga do que o último envio não altera a etapa). A CLI faz o mesmo com `delistd pipeline replies --needs-review` para listá-las e `delistd pipeline review <id> [--type t]` para resolver uma.

**Cartas de acompanhamento.** Com `options.followup` ativado, um broker sem nenhuma resposta depois do prazo recebe uma carta de acompanhamento (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`) no próximo envio; ela aparece no histórico e no relatório de provas com esse nome de modelo. Qualquer resposta, inclusive uma devolução ou uma resposta não classificada, faz o próximo envio voltar a ser um pedido comum, então classifique as respostas antes do próximo ciclo. Um broker que continue em silêncio depois da carta de acompanhamento só volta a ser contatado após `resend_after_days`; em vez disso, redija uma reclamação com `delistd complaint`.

**Cartas mínimas.** Com `options.minimal_details` ativado, as cartas levam apenas nome, e-mail e país, então espere mais respostas do tipo "precisamos de mais informações para encontrar você". Responda manualmente com o dado adicional que o broker pede; essa é a contrapartida prevista, não uma falha do broker.

**Respostas de outro domínio.** Uma resposta é associada a um broker primeiro pelo domínio do remetente e depois por um subdomínio dele (`mg.mailer.intelius.com` para `intelius.com`). Vale o domínio-pai indexado mais próximo, e plataformas compartilhadas, como `hubspot.com`, não são donas de nenhum subdomínio.

Uma plataforma de privacidade ou um helpdesk (OneTrust, Zendesk, Jira) que responda a partir do próprio domínio é associado pelo `Message-ID` que cita em `In-Reply-To` ou `References`: o broker é aquele cujo pedido levava esse id. O id citado é a forma como a resposta foi encontrada, então um sucesso ou um "sem dados" vindo de um remetente assim ainda precisa de um resultado `dmarc` ou `dkim` positivo; caso contrário, fica retido para revisão.

Quando nada disso corresponde, `delistd monitor --unmatched` lista os e-mails recentes que parecem uma resposta (o domínio de uma plataforma de privacidade ou um assunto com cara de privacidade), e `delistd monitor --attach <message-id> --broker <id>` arquiva um deles no broker que você indicar. Você o leu, então ele conta como atestado, e o `Message-ID` dele é guardado para que a próxima resposta da plataforma nessa conversa seja associada sozinha. Nada é salvo até você fazer a associação.

Continuam sem associação: uma resposta de outro domínio que não cite nada nosso (muitos sistemas de tickets enviam o primeiro aviso de recebimento como uma conversa nova) e uma resposta a um pedido sem `Message-ID` salvo, como um que foi marcado como enviado manualmente.

**Qual perfil recebe uma resposta.** Quando vários perfis compartilham uma caixa de correio, a resposta é arquivada no perfil cujo e-mail levava o `Message-ID` que ela cita (`In-Reply-To` ou `References`). Uma resposta que não cita nenhum vai para o perfil que enviou e-mail a esse broker mais recentemente.

**Limites de conexão.** O `monitor` dá a cada caixa de entrada 30 segundos para conectar, 60 segundos por comando IMAP e 5 minutos no total, para que um servidor travado não paralise uma análise.

Depois de tratar uma resposta, tire-a da caixa de entrada (a Lixeira serve: é
reversível, e nada aqui esvazia a lixeira).

## Resposta → ação

As classificações correspondem a `ResponseType` em `internal/inbox/response.go`.

| A resposta diz | Tipo | Ação |
|---|---|---|
| Exclusão concluída / suprimido / "não temos mais os seus dados" | `success` | nenhuma: arquive o e-mail |
| "Sem registro / sem correspondência com você" por parte de um broker genuíno | `no_data_held` (sem dados) | nenhuma: continua sendo um broker real, uma nova coleta futura pode voltar a listá-lo |
| "Não somos um data broker" / "Apenas B2B, fora do escopo" | `rejected` | confira a política de privacidade. Se a empresa não tiver dados de pessoas além dos próprios clientes: remova a entrada de `data/brokers.yaml` e depois verifique o piso de contagem (abaixo). Se ela só tiver pessoas em sua função profissional: defina `b2b: true` e adicione uma nota datada. Se uma empresa B2B pedir para sair da lista: remova-a e registre-a em [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| "Não tratamos isso por e-mail - use o nosso formulário web / portal" | `form_required` | defina `email: ""`, defina/atualize `opt_out_url` com o formulário que indicam e acrescente uma linha de `notes:` datada |
| "Só temos dados do país X; parem de nos enviar pedidos de outros países" | - | defina `countries: [XX]` (código ISO) e acrescente uma linha de `notes:` datada; remova a entrada, em vez disso, se pedirem a remoção |
| Não age sem um documento de identidade oficial | - | primeiro recuse com `delistd pipeline refuse-id <id> --send` (solicitações do GDPR e do UK GDPR). Se insistirem: defina `category: requires-id`, acrescente uma linha de `notes:` datada (os usuários excluem essa categoria em bloco) |
| Link de confirmação / identidade para clicar | `confirmation_required` | clique nele (ou execute `delistd confirm`): sem alteração de dados. O `confirm` só abre links `https` no domínio do próprio broker |
| "Só mantemos IDs de publicidade móvel; envie o seu MAID / IDFA / AAID" | qualquer (uma sinalização, não um tipo) | Sinalizada como "Pede um ID de publicidade". Responda com `delistd pipeline reply-adid <id> [--label phone] --send` ou com a caixa "Responder com o ID de publicidade" na página de revisão. O ID vem de `advertising_ids` do perfil e vai uma única vez, para o endereço do próprio broker. Nunca o coloque em um modelo de pedido nem em `notes:`. As respostas salvas antes recebem a sinalização depois de `delistd monitor --reclassify` |
| Devolução / endereço inativo | `bounced` | `delistd bounces mark <id>`, ou defina `email: ""` + nota datada à mão. Nunca exclua um broker real por causa de uma devolução: `MarkEmailUnreachable` em `internal/broker/broker.go` existe para que o registro sobreviva até haver um endereço funcional |
| Recusa com base em uma isenção legal real (FCRA / GLBA / DPPA), beco sem saída genuíno | `rejected` | defina `email: ""`, acrescente uma linha de `notes:` datada que cite o fundamento; mantenha a linha (veja a entrada `goodhire`) |

Uma resposta `no_data_held` não exige ação, mas verifique-a primeiro: o pedido só passa a "Sem dados mantidos" quando a resposta é confiante (pelo menos 0,7) e não está sinalizada para revisão. Assuntos como "not found" ou "no record" não contam, por si só, como recusas; o corpo da mensagem é que decide. Use a ação de reclassificação (`monitor --reclassify`) em uma resposta mais antiga que ainda apareça como `rejected` e se leia como sem registro. As respostas condicionais e os pedidos de verificação de identidade continuam exigindo revisão.

A reclassificação trabalha a partir do texto salvo, sem buscar e-mails. Só resolve o pedido atual e o trabalho pendente substituído quando a última resposta é confiante, e mantém os pedidos e tarefas mais recentes, o trabalho concluído ou ignorado, o progresso manual do pipeline, as mensagens originais e as notas das tarefas.

"Remover a entrada" versus "apagar o e-mail" é uma questão de critério: remova quando a
empresa genuinamente não é um broker e não há nada a que voltar; apague o e-mail + acrescente
uma nota quando for um broker que simplesmente não dá para contatar por e-mail, ou um beco sem saída que vale a pena lembrar.

## Editando `data/brokers.yaml`

- **Notas datadas**: `notes: '<resumo> (YYYY-MM-DD): <detalhe, citando a resposta quando útil>'`. Acrescente a uma nota existente em vez de substituir o histórico dela.
- **Commits**: sempre que possível, a alteração de uma entrada por commit, com o escopo `fix(brokers):` ou `chore(brokers):`. Conventional Commits; o release-please os lê.
- **Arquivos gerados**: `site/data/brokers.json` e `site/data/guides.json` são produzidos por `delistd guides` e ignorados pelo git; o Hugo constrói as páginas de guias a partir deles (`site/content/brokers/_content.gotmpl`). Não os gere de novo por causa de uma edição de dados.
- **Piso de contagem**: depois de qualquer adição/remoção, execute `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, o site e a página de configuração web afirmam todos "1,400+": mantenha a contagem real igual ou superior a 1400 ou corrija todos eles ([auditing.md](auditing.md#the-public-count-claim)). O CI de `internal/broker` também falha abaixo de `MinSaneBrokerCount` (200).
