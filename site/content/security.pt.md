---
title: "Modelo de segurança e privacidade"
description: "O que o Delistd guarda, o que sai do seu computador, como as palavras-passe de correio são protegidas e as verificações aplicadas às respostas dos corretores, às ligações e às atualizações da lista."
---

Esta é uma tradução por conveniência; a versão em inglês é a que prevalece.

O Delistd corre no seu próprio computador. Esta página explica o que guarda, o que envia e como trata dados em que não pode confiar. As verificações descritas estão no código.

## O que sai do seu computador

- Os e-mails de pedido de eliminação seguem da sua conta de correio para os corretores. O Delistd lê as respostas com um início de sessão na sua própria caixa de correio. Se ativar as cópias (desativadas por predefinição), cada e-mail é também enviado para o seu próprio endereço.
- Os formulários de exclusão e as ligações de confirmação abrem-se no próprio sítio do corretor.
- O GitHub recebe um pedido da lista pública de corretores quando solicita uma atualização. Nenhum dos seus dados é enviado. Se ativar o aviso de listas novas (desativado por predefinição), o Delistd também pergunta uma vez por dia. Um assistente de IA ligado ao Delistd também pode fazer esta consulta.
- As contas Outlook.com iniciam sessão diretamente na Microsoft.
- Nada é enviado ao projeto Delistd. Não há conta, sincronização nem telemetria.

## O que é guardado

O seu perfil, as definições e o histórico são ficheiros em `~/.delistd`. O ficheiro de configuração só pode ser lido por si. As palavras-passe de correio são cifradas com uma chave associada ao seu computador e ao seu utilizador, pelo que um ficheiro copiado não funciona noutro lugar. Pode adicionar uma frase-passe; a partir daí, as palavras-passe não podem ser decifradas sem ela e não há recuperação se a esquecer. As suas marcações na lista de verificação de eliminação de contas ficam na base de dados do histórico e nunca no ficheiro de configuração.

## A interface web

Só escuta em localhost e não tem início de sessão. Rejeita pedidos para outros nomes de anfitrião e pedidos iniciados por outros sítios web. Se a executar num contentor, publique a porta apenas em `127.0.0.1`.

## As respostas não são de confiança

- Uma resposta que diz «feito» ou «não temos dados sobre si» só altera o estado de um pedido quando o servidor de correio recetor garantiu o remetente (um resultado DMARC ou DKIM positivo) ou a resposta cita a mensagem que enviou. Caso contrário, é guardada para a ler e sinalizada para revisão.
- Uma notificação de devolução sem essa prova nunca é usada para remover automaticamente o endereço de um corretor.
- Com vários perfis na mesma caixa de correio, uma resposta é arquivada no perfil cuja mensagem cita.
- As ligações de confirmação só são abertas se usarem `https`, apontarem para o domínio do próprio corretor remetente e permanecerem nele em cada redirecionamento. Os formulários só são preenchidos nas páginas `https` do próprio corretor.

## A lista de corretores

As atualizações são assinadas. O Delistd recusa listas que não estejam assinadas com a sua chave, e esta verificação não pode ser desativada. A lista decide para onde os seus dados são enviados por e-mail. Uma atualização é validada antes de substituir seja o que for, e o Delistd recusa uma atualização em que mais de 20 % dos corretores existentes tenham mudado o endereço de e-mail, a ligação de exclusão ou o sítio web (ou tenham sido adicionados ou removidos), a menos que indique `--force`. Depois de atualizar o Delistd, a lista incluída na nova versão prevalece sobre uma transferência mais antiga até voltar a atualizar.

## Limites de envio

O limite diário (450 por predefinição) conta-se para toda a caixa de correio: os perfis que enviam da mesma conta partilham-no, tal como os e-mails de eliminação de contas. O Delistd para após três falhas de autenticação seguidas.

Encontra todos os detalhes na [documentação de segurança](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). Para comunicar um problema, abra um [issue no GitHub](https://github.com/drumandbytes/delistd/issues) ou escreva para {{< param supportEmail >}}.

## Comunicar uma vulnerabilidade

Não abra uma issue público para uma vulnerabilidade de segurança. Use a [comunicação privada de vulnerabilidades](https://github.com/drumandbytes/delistd/security/advisories/new) do GitHub ou escreva para contact@drumandbytes.com. Recebe uma confirmação de receção em 5 dias úteis e uma primeira avaliação em 10. As correções são creditadas nas notas de versão. A política completa está na [política de segurança da Drumandbytes](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Nunca inclua uma palavra-passe ou um token.
