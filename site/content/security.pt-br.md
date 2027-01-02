---
title: "Modelo de segurança e privacidade"
description: "O que o Delistd guarda, o que sai do seu computador, como as senhas de e-mail são protegidas e as verificações aplicadas às respostas dos brokers, aos links e às atualizações da lista."
---

Esta é uma tradução por conveniência; a versão em inglês é a que prevalece.

O Delistd roda no seu próprio computador. Esta página explica o que ele guarda, o que envia e como trata dados em que não pode confiar. As verificações descritas estão no código.

## O que sai do seu computador

- Os e-mails de pedido de exclusão saem da sua conta de e-mail para os brokers. O Delistd lê as respostas com um login na sua própria caixa de entrada. Se você ativar as cópias (desativadas por padrão), cada e-mail também é enviado para o seu próprio endereço.
- Os formulários de exclusão e os links de confirmação abrem no próprio site do broker.
- O GitHub recebe uma solicitação da lista pública de brokers quando você pede uma atualização. Nenhum dado seu é enviado. Se você ativar o aviso de listas novas (desativado por padrão), o Delistd também pergunta uma vez por dia. Um assistente de IA conectado ao Delistd também pode fazer essa consulta.
- As contas do Outlook.com fazem login diretamente na Microsoft.
- Nada é enviado ao projeto Delistd. Não há conta, sincronização nem telemetria.

## O que é guardado

Seu perfil, suas configurações e seu histórico são arquivos em `~/.delistd`. O arquivo de configuração só pode ser lido por você. As senhas de e-mail são criptografadas com uma chave ligada à sua máquina e ao seu usuário, então um arquivo copiado não funciona em outro lugar. Você pode adicionar uma frase secreta; depois disso, as senhas não podem ser descriptografadas sem ela, e não há recuperação se você a esquecer. Suas marcações na lista de exclusão de contas ficam no banco de dados do histórico e nunca no arquivo de configuração.

## A interface web

Ela só escuta em localhost e não tem login. Rejeita solicitações para outros nomes de host e solicitações iniciadas por outros sites. Se você a executar em um contêiner, publique a porta apenas em `127.0.0.1`.

## As respostas não são confiáveis

- Uma resposta que diz «feito» ou «não temos dados sobre você» só altera o status de uma solicitação quando o servidor de e-mail receptor garantiu o remetente (um resultado DMARC ou DKIM aprovado) ou a resposta cita a mensagem que você enviou. Caso contrário, ela é guardada para você ler e sinalizada para revisão.
- Um aviso de devolução sem essa prova nunca é usado para remover automaticamente o endereço de um broker.
- Com vários perfis na mesma caixa de entrada, uma resposta é arquivada no perfil cuja mensagem ela cita.
- Os links de confirmação só são abertos se usarem `https`, apontarem para o domínio do próprio broker remetente e permanecerem nele em cada redirecionamento. Os formulários só são preenchidos nas páginas `https` do próprio broker.

## A lista de brokers

As atualizações são assinadas. O Delistd recusa listas que não estejam assinadas com a chave dele, e essa verificação não pode ser desativada. A lista decide para onde seus dados são enviados por e-mail. Uma atualização é validada antes de substituir qualquer coisa, e o Delistd recusa uma atualização em que mais de 20% dos brokers existentes tenham mudado o endereço de e-mail, o link de exclusão ou o site (ou tenham sido adicionados ou removidos), a menos que você use `--force`. Depois de atualizar o Delistd, a lista incluída na nova versão prevalece sobre um download mais antigo até você atualizar de novo.

## Limites de envio

O limite diário (450 por padrão) é contado para toda a caixa de entrada: perfis que enviam da mesma conta o compartilham, assim como os e-mails de exclusão de contas. O Delistd para após três falhas de autenticação seguidas.

Todos os detalhes estão na [documentação de segurança](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). Para relatar um problema, abra uma [issue no GitHub](https://github.com/drumandbytes/delistd/issues) ou escreva para {{< param supportEmail >}}.

## Relatar uma vulnerabilidade

Não abra uma issue pública para uma vulnerabilidade de segurança. Use o [relato privado de vulnerabilidades](https://github.com/drumandbytes/delistd/security/advisories/new) do GitHub ou escreva para contact@drumandbytes.com. Você recebe uma confirmação de recebimento em 5 dias úteis e uma primeira avaliação em 10. As correções são creditadas nas notas de versão. A política completa está na [política de segurança da Drumandbytes](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Nunca inclua uma senha ou token.
