---
title: "Privacidade"
description: "O que este site coleta (contagens agregadas de visitas, sem cookies), o que a ferramenta Delistd no seu computador não coleta (nada sobre o seu uso chega até nós) e o que a Drumandbytes OÜ conserva quando você pede ajuda paga na configuração."
---

Esta é uma tradução por conveniência; a versão em inglês é a que prevalece.

Sob este nome existem três realidades diferentes, com respostas bem distintas: a ferramenta e este site, que coletam quase nada, e o serviço opcional de configuração paga, que conserva alguns dos seus dados.

## A ferramenta

O Delistd roda no seu próprio computador. Seu perfil, os brokers que você contatou e
todas as respostas que recebeu ficam em um banco de dados local nesse computador. Os
pedidos de remoção seguem diretamente da sua conta de e-mail para o broker.

Nada é enviado para nós. Não há conta, nem sincronização, nem telemetria, nem nenhum
servidor nosso no caminho. Não poderíamos dizer quantas pessoas usam o Delistd, nem
a quais brokers elas escreveram, porque nunca recebemos nada disso.

Isso decorre da forma como a
ferramenta foi construída, e você pode verificar isso no código-fonte.

### O que sai da sua máquina

Estas são as únicas conexões que o Delistd faz. Cada uma é visível no código-fonte.

| Para | O que recebe | Quando |
| --- | --- | --- |
| Seu provedor de e-mail | Os e-mails de exclusão que você envia (SMTP) e um login para ler as respostas (IMAP). Se você ativar as cópias (desativadas por padrão), cada e-mail também é enviado para o seu próprio endereço | Quando você envia ou procura respostas |
| Os brokers de dados | O próprio pedido: seu nome e os dados que você informou, por e-mail a partir da sua própria caixa de entrada. Os formulários de exclusão e os links de confirmação abrem no site do broker | Quando você envia, preenche um formulário ou confirma um link |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Um download da lista pública de brokers. Nenhum dado seu; a solicitação só informa `delistd-update-brokers` | Somente quando você executa `delistd update` ou aperta o botão em Configurações. Se você ativar o aviso de listas novas (desativado por padrão), o Delistd também pergunta uma vez por dia. Um assistente de IA conectado ao Delistd também pode fazer essa consulta. |
| Microsoft | O login, para contas Outlook.com, Hotmail e Live | No login e quando o token é renovado |
| Seu assistente de IA | O que as ferramentas retornam, se você executar `delistd mcp` e aprovar um lote | Somente enquanto `delistd mcp` estiver em execução |

Nada mais é contatado. O Delistd não verifica se há novas versões, não carrega fontes nem scripts de outros sites e não envia relatórios de falha. O [modelo de segurança e privacidade](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) indica onde cada um desses pontos é aplicado no código.

### Login no Outlook.com

A Microsoft só aceita OAuth para contas Outlook.com, Hotmail e Live. Se você usar esse login, aprova o Delistd na página da própria Microsoft e o seu computador se comunica diretamente com a Microsoft. O login (um refresh token) fica guardado no seu computador, criptografado como uma senha, e é usado apenas para enviar seus pedidos e ler as respostas. A Drumandbytes registrou o aplicativo "Delistd" na Microsoft, mas não recebe tokens, nem e-mails, nem uma lista de quem fez login. A Microsoft, como provedora da sua conta, trata o login de acordo com os próprios termos de privacidade. A Microsoft mostra o aplicativo na página de aprovação como proveniente de um editor verificado (Drumandbytes OÜ). Você pode revogar o Delistd a qualquer momento nas permissões de aplicativos da sua conta Microsoft.

## Este site

O site é composto por páginas estáticas servidas pelo Cloudflare Pages. A Cloudflare
fica na frente dele e mantém dois tipos de contagens agregadas:

- Visualizações de página (Cloudflare Web Analytics): quais páginas são visitadas, aproximadamente
  quantas vezes, e os referenciadores.
- Referências: qual site ou link originou uma visita: o nome do site de origem (ou
  uma etiqueta curta que acrescentamos aos nossos próprios links) e o caminho da página, sem a
  query string. Conservadas por três meses.

Nenhuma define cookies, usa um identificador entre sites ou guarda o seu endereço
IP. Não há como identificarmos você individualmente nelas, e é também por isso que
não há banner de cookies para clicar.

Um operador terceirizado participa da entrega desta página:

| Quem | O que vê | Por quê |
| --- | --- | --- |
| Cloudflare | Seu endereço IP e os cabeçalhos da requisição, como qualquer servidor web | Servir o site, contagens agregadas de visitantes |

## Configuração e suporte pagos

A ferramenta e este site nunca veem suas credenciais nem as respostas dos brokers. Se você pedir um orçamento à [Drumandbytes OÜ](/pt-br/support/) ou pagar por ajuda na configuração, trata-se de uma relação distinta, e a Drumandbytes OÜ (Estônia, dados abaixo) é a controladora do tratamento do que ela envolve.

O que coletamos de você: seu nome e endereço de e-mail, o que você nos informa sobre a sua configuração (sistema operacional, país, provedor de e-mail), o horário escolhido e os dados de faturamento de uma nota fiscal. Você precisa nos fornecer esses dados para podermos fazer o orçamento e o trabalho.

| O quê | Por quê | Por quanto tempo |
| --- | --- | --- |
| Nome, endereço de e-mail e o que você nos escreveu | Para responder a você, fazer um orçamento e executar o trabalho | Enquanto o pedido ou o trabalho estiver em andamento; se você não se tornar cliente, são excluídos |
| Correspondência com clientes | Para dar suporte a você e tratar de qualquer reclamação | Até três anos após o trabalho, sendo depois excluída |
| Dados de faturamento em uma nota fiscal | Para faturar você e cumprir nossas obrigações contábeis | Sete anos, conforme exige a Lei de Contabilidade da Estônia |

As sessões de configuração ao vivo não são gravadas. Durante uma sessão podemos ver a sua tela, que pode mostrar seu perfil ou as respostas dos brokers, mas não guardamos nada disso. Você digita a senha da sua caixa de e-mail no seu próprio computador; nunca a recebemos, nem a anotamos, nem mantemos qualquer acesso ao seu equipamento depois.

Quem mais trata os dados: recorremos a alguns prestadores para isso, e eles agem segundo as nossas instruções:

| Quem | O que tratam | Por quê |
| --- | --- | --- |
| Stripe | Seus dados de pagamento e a nota fiscal | Cobrança, recibos e eventuais impostos |
| Nosso provedor de e-mail | Suas mensagens para nós e de nós | Responder a você |

Alguns desses prestadores podem tratar dados fora do EEE. Quando fazem isso, baseiam-se em garantias reconhecidas por lei, como uma decisão de adequação ou cláusulas contratuais padrão. Não vendemos seus dados nem os usamos para marketing, e não tomamos decisões automatizadas a seu respeito.

Os [termos da configuração paga](/support/terms/) cobrem o resto.

## Base legal

Análises agregadas, sem cookies, em um site público: interesse legítimo,
artigo 6, n.º 1, alínea f), do GDPR. Saber aproximadamente quantas pessoas encontram o projeto é
proporcional e não permite identificar ninguém.

Configuração e suporte pagos: diligências pré-contratuais a pedido seu e a
execução do contrato (artigo 6, n.º 1, alínea b)), e a conservação de notas fiscais porque a lei
exige (artigo 6, n.º 1, alínea c)).

## Seus direitos

Não mantemos dados pessoais seus provenientes deste site; nada é guardado além
das contagens agregadas e do que os operadores acima conservarem em seus próprios registros.
Por isso, não há nada seu que possamos exportar ou excluir.

Se você nos escreveu ou foi cliente, pode perguntar o que mantemos, pedir que
seja corrigido ou excluído, pedir que restrinjamos o uso, recebê-lo em um formato
utilizável ou se opor ao uso. A exclusão não abrange as notas fiscais que somos obrigados a conservar
por lei. Quando nos baseamos no seu consentimento, você pode retirá-lo a qualquer momento. Escreva para
<privacy@drumandbytes.com> e responderemos em até um mês.

Se você usar a ferramenta, os dados estão no seu computador, sob o seu controle. Exclua
o banco de dados e eles desaparecem.

## Quem é o responsável

O Delistd é operado pela Drumandbytes OÜ (código de registro 17599202), Uus-Sadama tn 21-207,
10120 Tallinn, Estônia. Escreva para <privacy@drumandbytes.com> sobre qualquer assunto desta
página, incluindo qualquer um dos direitos acima.

Você também pode levantar qualquer questão publicamente como uma
[issue no GitHub](https://github.com/drumandbytes/delistd/issues/new).

Se achar que erramos, você pode reclamar à Inspetoria de Proteção de Dados da Estônia
(Andmekaitse Inspektsioon, <https://www.aki.ee>) ou, se estiver em outro ponto da UE ou do EEE, à
sua autoridade nacional de proteção de dados; veja [Autoridades de privacidade](/pt-br/authorities/).
