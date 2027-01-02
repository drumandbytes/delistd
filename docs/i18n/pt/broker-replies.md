<!-- description: Como tratar as respostas dos corretores de dados aos seus pedidos de remoção: confirmações, verificações de identidade, recusas e o que o Delistd classifica automaticamente. -->

# Tratar as respostas dos corretores

O que fazer quando um corretor de dados (data broker) responde a um pedido de remoção. A maioria das respostas não exige
alterações no repositório; as que exigem são factos ao nível do corretor, registados em `data/brokers.yaml`.

## Como as respostas chegam até si

As respostas chegam à caixa de correio a partir da qual enviou. O `delistd monitor` obtém
por IMAP o correio de domínios de corretores, classifica cada mensagem (`internal/inbox/classify.go`) e escreve
as linhas do histórico e do pipeline; o `delistd pipeline` mostra o que ainda precisa de intervenção humana.
Ler a caixa de entrada à mão é o mesmo trabalho, sem as escritas na base de dados.

O estado de cada pedido (enviado, reconhecido, confirmado, em atraso) vive na sua caixa de correio e no
histórico SQLite; não neste repositório. Apenas os factos sobre o *próprio corretor* vão para
`data/brokers.yaml`. Veja [EU-NOTES.md](../EU-NOTES.md) para saber porque não existe aqui
um ficheiro de estado de revisão.

**Remetentes não verificados.** O cabeçalho `From` pode ser forjado, pelo que uma resposta que pareça de sucesso ou de "sem dados" só é considerada fiável quando o servidor recetor garantiu o remetente (`dmarc=pass`, ou `dkim=pass` para o domínio do remetente) ou quando a resposta cita o `Message-ID` de um e-mail que o Delistd enviou a esse corretor. Caso contrário, fica retida: guardada como "requer revisão", com a confiança limitada a 0,5 e sem alteração do estado do pedido; a página Fluxo mostra-a para que a leia. O cabeçalho `Authentication-Results` só é considerado quando o seu authserv-id corresponde ao domínio do host da caixa de entrada, a um fornecedor conhecido ou a `inbox.auth_server_id`, e o DKIM tem de estar assinado pelo domínio do remetente (`header.d`; `header.i` apenas como recurso; alinhamento relaxado). O correio sem cabeçalho fiável conta como não verificado, não como forjado. "Marcar como revisto" remove a sinalização e, numa resposta de sucesso ou de sem dados, aplica o estado; uma resposta revista não volta a ser sinalizada por uma nova análise nem por `monitor --reclassify`. Os avisos de devolução têm a mesma verificação, e uma devolução que cite um `Message-ID` enviado pelo Delistd também conta como verificada; qualquer outra, relativa a um endereço de corretor real, é indicada como não verificada e só é limpa com `bounces clear --include-unverified`. A página da resposta e o comando `delistd pipeline replies` indicam porque o remetente não foi verificado.

**Definir pessoalmente o tipo de uma resposta.** Quando o classificador não consegue perceber o que uma resposta significa ("We do not hold any personal data about you", "The data related to the details you provided has been deleted"), abra-a a partir de "Requer revisão" e use "Defina o tipo manualmente" na página de revisão: concluído, sem dados detidos, formulário necessário, confirmação necessária ou rejeitado. O tipo é guardado com confiança total, as sinalizações são removidas, uma nova análise ou `delistd monitor --reclassify` não lhe toca, e o pedido mais recente ao corretor passa para a fase correspondente, tal como se a resposta tivesse chegado classificada dessa forma (uma resposta mais antiga do que o último envio não altera a fase). A CLI faz o mesmo com `delistd pipeline replies --needs-review` para as listar e `delistd pipeline review <id> [--type t]` para resolver uma.

**Cartas de seguimento.** Com `options.followup` ativado, um corretor sem qualquer resposta depois do prazo recebe uma carta de seguimento (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`) no envio seguinte; aparece no histórico e no relatório de provas com esse nome de modelo. Qualquer resposta, incluindo uma devolução ou uma resposta não classificada, faz com que o envio seguinte volte a ser um pedido normal, por isso classifique as respostas antes do ciclo seguinte. Um corretor que continue em silêncio depois da carta de seguimento só volta a ser contactado após `resend_after_days`; em vez disso, redija uma reclamação com `delistd complaint`.

**Cartas mínimas.** Com `options.minimal_details` ativado, as cartas levam apenas nome, e-mail e país, por isso conte com mais respostas do tipo "precisamos de mais informações para o encontrar". Responda-lhes à mão com o dado adicional que o corretor pede; é essa a contrapartida prevista, não uma falha do corretor.

**Respostas de outro domínio.** Uma resposta é associada a um corretor primeiro pelo domínio do remetente e depois por um subdomínio dele (`mg.mailer.intelius.com` para `intelius.com`). Prevalece o domínio-pai indexado mais próximo, e as plataformas partilhadas, como `hubspot.com`, não são donas de nenhum subdomínio.

Uma plataforma de privacidade ou um helpdesk (OneTrust, Zendesk, Jira) que responda a partir do seu próprio domínio é associado através do `Message-ID` que cita em `In-Reply-To` ou `References`: o corretor é aquele cujo pedido levava esse id. O id citado é a forma como a resposta foi encontrada, pelo que um sucesso ou um "sem dados" vindo de um remetente assim continua a precisar de um resultado `dmarc` ou `dkim` positivo; caso contrário, fica retido para revisão.

Quando nada disto corresponde, `delistd monitor --unmatched` lista o correio recente que parece uma resposta (o domínio de uma plataforma de privacidade ou um assunto com ar de privacidade), e `delistd monitor --attach <message-id> --broker <id>` arquiva uma dessas mensagens no corretor que indicar. Foi lida por si, por isso conta como garantida, e o seu próprio `Message-ID` é guardado para que a resposta seguinte da plataforma nessa conversa seja associada automaticamente. Nada é guardado até fazer a associação.

Continuam sem associação: uma resposta de outro domínio que não cite nada nosso (muitos sistemas de tickets enviam o primeiro aviso de receção como uma conversa nova) e uma resposta a um pedido sem `Message-ID` guardado, como um que tenha sido marcado como enviado à mão.

**Que perfil recebe uma resposta.** Quando vários perfis partilham uma caixa de correio, uma resposta é arquivada no perfil cujo e-mail levava o `Message-ID` que ela cita (`In-Reply-To` ou `References`). Uma resposta que não cita nenhum vai para o perfil que enviou e-mail a esse corretor mais recentemente.

**Limites de ligação.** O `monitor` dá a cada caixa de entrada 30 segundos para ligar, 60 segundos por comando IMAP e 5 minutos no total, para que um servidor bloqueado não possa travar uma análise.

Depois de tratar uma resposta, retire-a da caixa de entrada (o Lixo serve: é
reversível, e nada aqui esvazia o lixo).

## Resposta → ação

As classificações correspondem a `ResponseType` em `internal/inbox/response.go`.

| A resposta diz | Tipo | Ação |
|---|---|---|
| Eliminação concluída / suprimido / "já não temos os seus dados" | `success` | nenhuma: arquive o e-mail |
| "Sem registo / sem correspondência consigo" por parte de um corretor genuíno | `no_data_held` (sem dados) | nenhuma: continua a ser um corretor real, uma nova recolha futura pode voltar a listá-lo |
| "Não somos um corretor de dados" / "Apenas B2B, fora do âmbito" | `rejected` | verifique a política de privacidade. Se a empresa não tiver dados de pessoas além dos próprios clientes: remova a entrada de `data/brokers.yaml` e depois verifique o limite mínimo de contagem (abaixo). Se só tiver pessoas na sua função profissional: defina `b2b: true` e acrescente uma nota datada. Se uma empresa B2B pedir para sair da lista: remova-a e registe-a em [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| "Não tratamos isto por e-mail - use o nosso formulário web / portal" | `form_required` | defina `email: ""`, defina/atualize `opt_out_url` com o formulário que indicam e acrescente uma linha de `notes:` datada |
| "Só detemos dados do país X; deixem de nos enviar pedidos de outros países" | - | defina `countries: [XX]` (código ISO) e acrescente uma linha de `notes:` datada; remova antes a entrada se pedirem a remoção |
| Não age sem um documento de identificação oficial | - | primeiro recuse com `delistd pipeline refuse-id <id> --send` (pedidos ao abrigo do RGPD e do UK GDPR). Se insistirem: defina `category: requires-id`, acrescente uma linha de `notes:` datada (os utilizadores excluem esta categoria em bloco) |
| Ligação de confirmação / identidade para clicar | `confirmation_required` | clique nela (ou execute `delistd confirm`): sem alteração de dados. O `confirm` só abre ligações `https` no domínio do próprio corretor |
| "Só detemos IDs de publicidade móvel; envie o seu MAID / IDFA / AAID" | qualquer (uma sinalização, não um tipo) | Sinalizada como "Pede um ID de publicidade". Responda com `delistd pipeline reply-adid <id> [--label phone] --send` ou com a caixa "Responder com o ID de publicidade" na página de revisão. O ID vem de `advertising_ids` do perfil e vai uma só vez, para o endereço do próprio corretor. Nunca o coloque num modelo de pedido nem em `notes:`. As respostas guardadas anteriormente recebem a sinalização depois de `delistd monitor --reclassify` |
| Devolução / endereço inativo | `bounced` | `delistd bounces mark <id>`, ou defina `email: ""` + nota datada à mão. Nunca elimine um corretor real por causa de uma devolução: `MarkEmailUnreachable` em `internal/broker/broker.go` existe para que o registo sobreviva até haver um endereço funcional |
| Recusa com base numa isenção legal real (FCRA / GLBA / DPPA), beco sem saída genuíno | `rejected` | defina `email: ""`, acrescente uma linha de `notes:` datada que cite o fundamento; mantenha a linha (veja a entrada `goodhire`) |

Uma resposta `no_data_held` não exige ação, mas verifique-a primeiro: o pedido só passa a "Sem dados detidos" quando a resposta é confiante (pelo menos 0,7) e não está sinalizada para revisão. Assuntos como "not found" ou "no record" não contam, por si só, como recusas; o corpo da mensagem é que decide. Use a ação Reclassificar (`monitor --reclassify`) numa resposta mais antiga que ainda apareça como `rejected` e se leia como sem registo. As respostas condicionais e os pedidos de verificação de identidade continuam a exigir revisão.

A reclassificação trabalha a partir do texto guardado, sem obter correio. Só resolve o pedido atual e o trabalho pendente substituído quando a última resposta é confiante, e mantém os pedidos e tarefas mais recentes, o trabalho concluído ou ignorado, o progresso manual do pipeline, as mensagens originais e as notas das tarefas.

"Remover a entrada" versus "apagar o e-mail" é uma questão de critério: elimine quando a
empresa genuinamente não é um corretor e não há nada a que regressar; apague o e-mail + acrescente
uma nota quando for um corretor que simplesmente não consegue contactar por e-mail, ou um beco sem saída que vale a pena recordar.

## Editar `data/brokers.yaml`

- **Notas datadas**: `notes: '<resumo> (YYYY-MM-DD): <pormenor, citando a resposta quando útil>'`. Acrescente a uma nota existente em vez de substituir o seu histórico.
- **Commits**: sempre que possível, a alteração de uma entrada por commit, com o âmbito `fix(brokers):` ou `chore(brokers):`. Conventional Commits; o release-please lê-os.
- **Ficheiros gerados**: `site/data/brokers.json` e `site/data/guides.json` são produzidos por `delistd guides` e ignorados pelo git; o Hugo constrói as páginas de guias a partir deles (`site/content/brokers/_content.gotmpl`). Não os volte a gerar por uma edição de dados.
- **Limite mínimo de contagem**: depois de qualquer adição/remoção, execute `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, o website e a página de configuração web afirmam todos "1,400+": mantenha a contagem real igual ou superior a 1400 ou corrija-os todos ([auditing.md](auditing.md#the-public-count-claim)). O CI de `internal/broker` também falha abaixo de `MinSaneBrokerCount` (200).
