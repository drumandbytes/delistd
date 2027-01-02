---
title: "Privacidade"
description: "O que este website recolhe (contagens agregadas de visitas, sem cookies), o que a ferramenta Delistd no seu computador não recolhe (nada sobre a sua utilização chega até nós) e o que a Drumandbytes OÜ conserva quando pede ajuda paga na configuração."
---

Esta é uma tradução por conveniência; a versão em inglês é a que prevalece.

Sob este nome existem três realidades diferentes, com respostas muito distintas: a ferramenta e este website, que recolhem quase nada, e o serviço opcional de configuração paga, que conserva alguns dos seus dados.

## A ferramenta

O Delistd corre no seu próprio computador. O seu perfil, os corretores que contactou e
todas as respostas que recebeu ficam numa base de dados local nesse computador. Os
pedidos de remoção seguem diretamente da sua conta de email para o corretor.

Nada nos é enviado. Não há conta, nem sincronização, nem telemetria, nem nenhum
servidor nosso pelo caminho. Não poderíamos dizer-lhe quantas pessoas usam o Delistd, nem
a que corretores escreveram, porque nunca recebemos nada disso.

Isto decorre da forma como a
ferramenta foi construída, e pode verificá-lo no código-fonte.

### O que sai do seu computador

Estas são as únicas ligações que o Delistd estabelece. Cada uma é visível no código-fonte.

| Para | O que recebe | Quando |
| --- | --- | --- |
| O seu fornecedor de correio | Os e-mails de eliminação que envia (SMTP) e um início de sessão para ler as respostas (IMAP). Se ativar as cópias (desativadas por predefinição), cada e-mail é também enviado para o seu próprio endereço | Quando envia ou procura respostas |
| Os corretores de dados | O próprio pedido: o seu nome e os dados que introduziu, por e-mail a partir da sua própria caixa de correio. Os formulários de exclusão e as ligações de confirmação abrem-se no sítio do corretor | Quando envia, preenche um formulário ou confirma uma ligação |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Uma transferência da lista pública de corretores. Nenhum dos seus dados; o pedido indica apenas `delistd-update-brokers` | Apenas quando executa `delistd update` ou prime o botão nas Definições. Se ativar o aviso de listas novas (desativado por predefinição), o Delistd também pergunta uma vez por dia. Um assistente de IA ligado ao Delistd também pode fazer esta consulta. |
| Microsoft | O início de sessão, para contas Outlook.com, Hotmail e Live | No início de sessão e quando o token é renovado |
| O seu assistente de IA | O que as ferramentas devolvem, se executar `delistd mcp` e aprovar um lote | Apenas enquanto `delistd mcp` estiver em execução |

Nada mais é contactado. O Delistd não verifica se há versões novas, não carrega tipos de letra nem scripts de outros sítios e não envia relatórios de falhas. O [modelo de segurança e privacidade](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) indica onde cada um destes pontos é aplicado no código.

### Iniciar sessão no Outlook.com

A Microsoft só aceita OAuth para contas Outlook.com, Hotmail e Live. Se utilizar esse início de sessão, aprova o Delistd na página da própria Microsoft e o seu computador comunica diretamente com a Microsoft. O início de sessão (um refresh token) fica guardado no seu computador, cifrado como uma palavra-passe, e é usado apenas para enviar os seus pedidos e ler as respostas. A Drumandbytes registou a aplicação "Delistd" na Microsoft, mas não recebe tokens, nem correio, nem uma lista de quem iniciou sessão. A Microsoft, enquanto fornecedora da sua conta, trata o início de sessão ao abrigo dos seus próprios termos de privacidade. A Microsoft mostra a aplicação na sua página de aprovação como proveniente de um editor verificado (Drumandbytes OÜ). Pode revogar o Delistd a qualquer momento nas permissões de aplicações da sua conta Microsoft.

## Este website

O site é composto por páginas estáticas servidas pelo Cloudflare Pages. A Cloudflare
está à frente dele e mantém dois tipos de contagens agregadas:

- Visualizações de página (Cloudflare Web Analytics): que páginas são visitadas, aproximadamente
  quantas vezes, e os referenciadores.
- Referências: que site ou ligação originou uma visita: o nome do site de origem (ou
  uma etiqueta curta que acrescentamos às nossas próprias ligações) e o caminho da página, sem a
  query string. Conservadas durante três meses.

Nenhuma define cookies, usa um identificador entre sites ou guarda o seu endereço
IP. Não há forma de o identificarmos individualmente nelas, e é também por isso que
não há banner de cookies para clicar.

Um subcontratante intervém na entrega desta página:

| Quem | O que vê | Porquê |
| --- | --- | --- |
| Cloudflare | O seu endereço IP e os cabeçalhos do pedido, como qualquer servidor web | Servir o site, contagens agregadas de visitantes |

## Configuração e suporte pagos

A ferramenta e este website nunca veem as suas credenciais nem as respostas dos corretores. Se pedir um orçamento à [Drumandbytes OÜ](/pt/support/) ou pagar por ajuda na configuração, trata-se de uma relação distinta, e a Drumandbytes OÜ (Estónia, dados abaixo) é a responsável pelo tratamento do que ela envolve.

O que recolhemos de si: o seu nome e endereço de email, o que nos indica sobre a sua configuração (sistema operativo, país, fornecedor de email), o horário escolhido e os dados de faturação de uma fatura. Tem de nos fornecer estes dados para podermos fazer o orçamento e o trabalho.

| O quê | Porquê | Durante quanto tempo |
| --- | --- | --- |
| Nome, endereço de email e o que nos escreveu | Para lhe responder, fazer um orçamento e executar o trabalho | Enquanto o pedido ou o trabalho estiver em curso; se não se tornar cliente, são eliminados |
| Correspondência com clientes | Para o apoiar e tratar de qualquer reclamação | Até três anos após o trabalho, sendo depois eliminada |
| Dados de faturação numa fatura | Para lhe faturar e cumprir as nossas obrigações contabilísticas | Sete anos, conforme exige a Lei da Contabilidade da Estónia |

As sessões de configuração em direto não são gravadas. Durante uma sessão podemos ver o seu ecrã, que pode mostrar o seu perfil ou as respostas dos corretores, mas não guardamos nada disso. Escreve a palavra-passe da sua caixa de correio no seu próprio computador; nunca a recebemos, nem a anotamos, nem mantemos qualquer acesso ao seu equipamento depois.

Quem mais trata os dados: recorremos a alguns prestadores para o assegurar, e eles agem segundo as nossas instruções:

| Quem | O que tratam | Porquê |
| --- | --- | --- |
| Stripe | Os seus dados de pagamento e a fatura | Cobrança, recibos e eventuais impostos |
| O nosso fornecedor de email | As suas mensagens para nós e de nós | Responder-lhe |

Alguns destes prestadores podem tratar dados fora do EEE. Quando o fazem, baseiam-se em garantias reconhecidas por lei, como uma decisão de adequação ou cláusulas contratuais-tipo. Não vendemos os seus dados nem os usamos para marketing, e não tomamos decisões automatizadas a seu respeito.

Os [termos da configuração paga](/support/terms/) abrangem o resto.

## Fundamento jurídico

Análises agregadas, sem cookies, num site público: interesse legítimo,
artigo 6.º, n.º 1, alínea f), do RGPD. Saber aproximadamente quantas pessoas encontram o projeto é
proporcionado e não permite identificar ninguém.

Configuração e suporte pagos: diligências prévias a pedido seu antes da celebração de um contrato e
a execução do mesmo (artigo 6.º, n.º 1, alínea b)), e a conservação de faturas porque a lei
o exige (artigo 6.º, n.º 1, alínea c)).

## Os seus direitos

Não detemos dados pessoais seus provenientes deste website; nada é guardado para além
das contagens agregadas e do que os subcontratantes acima conservarem nos seus próprios registos.
Por isso, não há nada seu que possamos exportar ou eliminar.

Se nos escreveu ou foi cliente, pode perguntar-nos o que detemos, pedir que
seja retificado ou apagado, pedir que limitemos o seu tratamento, recebê-lo num formato
utilizável ou opor-se à sua utilização. A eliminação não abrange as faturas que somos obrigados a conservar
por lei. Quando nos baseamos no seu consentimento, pode retirá-lo a qualquer momento. Escreva para
<privacy@drumandbytes.com> e respondemos no prazo de um mês.

Se utilizar a ferramenta, os dados estão no seu computador, sob o seu controlo. Elimine
a base de dados e desaparecem.

## Quem é o responsável

O Delistd é gerido pela Drumandbytes OÜ (código de registo 17599202), Uus-Sadama tn 21-207,
10120 Tallinn, Estónia. Escreva para <privacy@drumandbytes.com> sobre qualquer assunto desta
página, incluindo qualquer um dos direitos acima.

Pode também levantar qualquer questão publicamente como uma
[issue no GitHub](https://github.com/drumandbytes/delistd/issues/new).

Se considerar que nos enganámos, pode apresentar reclamação à Inspeção de Proteção de Dados da Estónia
(Andmekaitse Inspektsioon, <https://www.aki.ee>) ou, se estiver noutro ponto da UE ou do EEE, à
sua autoridade nacional de proteção de dados; veja [Autoridades de privacidade](/pt/authorities/).
