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

**Remetentes não verificados.** O cabeçalho `From` pode ser forjado, então uma resposta que pareça de sucesso ou de "sem dados" só é considerada confiável quando o servidor receptor atestou o remetente (`dmarc=pass`, ou `dkim=pass` para o domínio do remetente) ou quando a resposta cita o `Message-ID` de um e-mail que o Delistd enviou a esse broker. Caso contrário, ela é salva, marcada como "precisa de revisão" com a confiança limitada a 0,5, e não avança a etapa do pipeline; a página Pipeline a mostra para você ler. E-mail sem o cabeçalho `Authentication-Results` conta como não verificado, não como forjado. Os avisos de devolução passam pela mesma verificação: um aviso referente a um endereço de broker real sem resultado DMARC ou DKIM positivo é informado como não verificado e nunca é limpo automaticamente.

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
| "Não somos um data broker" / "Apenas B2B, fora do escopo" | `rejected` | remova a entrada de `data/brokers.yaml` e depois verifique o piso de contagem (abaixo) |
| "Não tratamos isso por e-mail - use o nosso formulário web / portal" | `form_required` | defina `email: ""`, defina/atualize `opt_out_url` com o formulário que indicam e acrescente uma linha de `notes:` datada |
| "Só temos dados do país X; parem de nos enviar pedidos de outros países" | - | defina `countries: [XX]` (código ISO) e acrescente uma linha de `notes:` datada; remova a entrada, em vez disso, se pedirem a remoção |
| Não age sem um documento de identidade oficial | - | defina `category: requires-id`, acrescente uma linha de `notes:` datada (os usuários excluem essa categoria em bloco) |
| Link de confirmação / identidade para clicar | `confirmation_required` | clique nele (ou execute `delistd confirm`): sem alteração de dados. O `confirm` só abre links `https` no domínio do próprio broker |
| Devolução / endereço inativo | `bounced` | `delistd mark-bounced <id>`, ou defina `email: ""` + nota datada à mão. Nunca exclua um broker real por causa de uma devolução: `MarkEmailUnreachable` em `internal/broker/broker.go` existe para que o registro sobreviva até haver um endereço funcional |
| Recusa com base em uma isenção legal real (FCRA / GLBA / DPPA), beco sem saída genuíno | `rejected` | defina `email: ""`, acrescente uma linha de `notes:` datada que cite o fundamento; mantenha a linha (veja a entrada `goodhire`) |

Uma resposta `no_data_held` não exige ação, mas verifique-a primeiro: o pedido só passa a "No data held" quando a resposta é confiante (pelo menos 0,7) e não está sinalizada para revisão. Assuntos como "not found" ou "no record" não contam, por si só, como recusas; o corpo da mensagem é que decide. Use a ação de reclassificação (`monitor --reclassify`) em uma resposta mais antiga que ainda apareça como `rejected` e se leia como sem registro. As respostas condicionais e os pedidos de verificação de identidade continuam exigindo revisão.

A reclassificação trabalha a partir do texto salvo, sem buscar e-mails. Só resolve o pedido atual e o trabalho pendente substituído quando a última resposta é confiante, e mantém os pedidos e tarefas mais recentes, o trabalho concluído ou ignorado, o progresso manual do pipeline, as mensagens originais e as notas das tarefas.

"Remover a entrada" versus "apagar o e-mail" é uma questão de critério: remova quando a
empresa genuinamente não é um broker e não há nada a que voltar; apague o e-mail + acrescente
uma nota quando for um broker que simplesmente não dá para contatar por e-mail, ou um beco sem saída que vale a pena lembrar.

## Editando `data/brokers.yaml`

- **Notas datadas**: `notes: '<resumo> (YYYY-MM-DD): <detalhe, citando a resposta quando útil>'`. Acrescente a uma nota existente em vez de substituir o histórico dela.
- **Commits**: sempre que possível, a alteração de uma entrada por commit, com o escopo `fix(brokers):` ou `chore(brokers):`. Conventional Commits; o release-please os lê.
- **Arquivos gerados**: `site/data/brokers.json` e `site/data/guides.json` são produzidos por `delistd guides` e ignorados pelo git; o Hugo constrói as páginas de guias a partir deles (`site/content/brokers/_content.gotmpl`). Não os gere de novo por causa de uma edição de dados.
- **Piso de contagem**: depois de qualquer adição/remoção, execute `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, o site e a página de configuração web afirmam todos "1,300+": mantenha a contagem real igual ou superior a 1300 ou corrija todos eles ([auditing.md](auditing.md#the-public-count-claim)). O CI de `internal/broker` também falha abaixo de `MinSaneBrokerCount` (200).
