<!-- description: Como tratar as respostas dos data brokers aos seus pedidos de remoção: confirmações, verificações de identidade, recusas e o que o Delistd classifica automaticamente. -->

# Tratar as respostas dos brokers

O que fazer quando um data broker responde a um pedido de remoção. A maioria das respostas não exige
alterações no repositório; as que exigem são factos ao nível do broker, registados em `data/brokers.yaml`.

## Como as respostas chegam até si

As respostas chegam à caixa de correio a partir da qual enviou. O `delistd monitor` obtém
por IMAP o correio de domínios de brokers, classifica cada mensagem (`internal/inbox/classify.go`) e escreve
as linhas do histórico e do pipeline; o `delistd pipeline` mostra o que ainda precisa de intervenção humana.
Ler a caixa de entrada à mão é o mesmo trabalho, sem as escritas na base de dados.

O estado de cada pedido (enviado, reconhecido, confirmado, em atraso) vive na sua caixa de correio e no
histórico SQLite; não neste repositório. Apenas os factos sobre o *próprio broker* vão para
`data/brokers.yaml`. Veja [EU-NOTES.md](../EU-NOTES.md) para saber porque não existe aqui
um ficheiro de estado de revisão.

**Remetentes não verificados.** O cabeçalho `From` pode ser forjado, pelo que uma resposta que pareça de sucesso ou de "sem dados" só é considerada fiável quando o servidor recetor garantiu o remetente (`dmarc=pass`, ou `dkim=pass` para o domínio do remetente) ou quando a resposta cita o `Message-ID` de um email que o Delistd enviou a esse broker. Caso contrário, é guardada, marcada como "precisa de revisão" com a confiança limitada a 0,5, e não faz avançar a fase do pipeline; a página Pipeline mostra-a para que a leia. O correio sem cabeçalho `Authentication-Results` conta como não verificado, não como forjado. Os avisos de devolução têm a mesma verificação: um aviso relativo a um endereço de broker real sem resultado DMARC ou DKIM positivo é indicado como não verificado e nunca é limpo automaticamente.

**Que perfil recebe uma resposta.** Quando vários perfis partilham uma caixa de correio, uma resposta é arquivada no perfil cujo email levava o `Message-ID` que ela cita (`In-Reply-To` ou `References`). Uma resposta que não cita nenhum vai para o perfil que enviou email a esse broker mais recentemente.

**Limites de ligação.** O `monitor` dá a cada caixa de entrada 30 segundos para ligar, 60 segundos por comando IMAP e 5 minutos no total, para que um servidor bloqueado não possa travar uma análise.

Depois de tratar uma resposta, retire-a da caixa de entrada (o Lixo serve: é
reversível, e nada aqui esvazia o lixo).

## Resposta → ação

As classificações correspondem a `ResponseType` em `internal/inbox/response.go`.

| A resposta diz | Tipo | Ação |
|---|---|---|
| Eliminação concluída / suprimido / "já não temos os seus dados" | `success` | nenhuma: arquive o email |
| "Sem registo / sem correspondência consigo" por parte de um broker genuíno | `no_data_held` (sem dados) | nenhuma: continua a ser um broker real, uma nova recolha futura pode voltar a listá-lo |
| "Não somos um data broker" / "Apenas B2B, fora do âmbito" | `rejected` | remova a entrada de `data/brokers.yaml` e depois verifique o limite mínimo de contagem (abaixo) |
| "Não tratamos isto por email - use o nosso formulário web / portal" | `form_required` | defina `email: ""`, defina/atualize `opt_out_url` com o formulário que indicam e acrescente uma linha de `notes:` datada |
| "Só detemos dados do país X; deixem de nos enviar pedidos de outros países" | - | defina `countries: [XX]` (código ISO) e acrescente uma linha de `notes:` datada; remova antes a entrada se pedirem a remoção |
| Não age sem um documento de identificação oficial | - | defina `category: requires-id`, acrescente uma linha de `notes:` datada (os utilizadores excluem esta categoria em bloco) |
| Ligação de confirmação / identidade para clicar | `confirmation_required` | clique nela (ou execute `delistd confirm`): sem alteração de dados. O `confirm` só abre ligações `https` no domínio do próprio broker |
| Devolução / endereço inativo | `bounced` | `delistd mark-bounced <id>`, ou defina `email: ""` + nota datada à mão. Nunca elimine um broker real por causa de uma devolução: `MarkEmailUnreachable` em `internal/broker/broker.go` existe para que o registo sobreviva até haver um endereço funcional |
| Recusa com base numa isenção legal real (FCRA / GLBA / DPPA), beco sem saída genuíno | `rejected` | defina `email: ""`, acrescente uma linha de `notes:` datada que cite o fundamento; mantenha a linha (veja a entrada `goodhire`) |

Uma resposta `no_data_held` não exige ação, mas verifique-a primeiro: o pedido só passa a "No data held" quando a resposta é confiante (pelo menos 0,7) e não está sinalizada para revisão. Assuntos como "not found" ou "no record" não contam, por si só, como recusas; o corpo da mensagem é que decide. Use a ação de reclassificação (`monitor --reclassify`) numa resposta mais antiga que ainda apareça como `rejected` e se leia como sem registo. As respostas condicionais e os pedidos de verificação de identidade continuam a exigir revisão.

A reclassificação trabalha a partir do texto guardado, sem obter correio. Só resolve o pedido atual e o trabalho pendente substituído quando a última resposta é confiante, e mantém os pedidos e tarefas mais recentes, o trabalho concluído ou ignorado, o progresso manual do pipeline, as mensagens originais e as notas das tarefas.

"Remover a entrada" versus "apagar o email" é uma questão de critério: elimine quando a
empresa genuinamente não é um broker e não há nada a que regressar; apague o email + acrescente
uma nota quando for um broker que simplesmente não consegue contactar por email, ou um beco sem saída que vale a pena recordar.

## Editar `data/brokers.yaml`

- **Notas datadas**: `notes: '<resumo> (YYYY-MM-DD): <pormenor, citando a resposta quando útil>'`. Acrescente a uma nota existente em vez de substituir o seu histórico.
- **Commits**: sempre que possível, a alteração de uma entrada por commit, com o âmbito `fix(brokers):` ou `chore(brokers):`. Conventional Commits; o release-please lê-os.
- **Ficheiros gerados**: `site/data/brokers.json` e `site/data/guides.json` são produzidos por `delistd guides` e ignorados pelo git; o Hugo constrói as páginas de guias a partir deles (`site/content/brokers/_content.gotmpl`). Não os volte a gerar por uma edição de dados.
- **Limite mínimo de contagem**: depois de qualquer adição/remoção, execute `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, o website e a página de configuração web afirmam todos "1,300+": mantenha a contagem real igual ou superior a 1300 ou corrija-os todos ([auditing.md](auditing.md#the-public-count-claim)). O CI de `internal/broker` também falha abaixo de `MinSaneBrokerCount` (200).
