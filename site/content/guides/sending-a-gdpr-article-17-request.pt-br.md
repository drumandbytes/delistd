---
title: "Enviando um pedido com base no artigo 17 do GDPR"
description: "Como enviar um pedido de apagamento com base no artigo 17 do GDPR: o que escrever, a quem enviar, como os brokers têm de responder e as exceções que podem legitimamente invocar."
---

Se você mora na UE ou no EEE, o **artigo 17 do GDPR** lhe dá o direito de
obter de uma empresa o apagamento dos dados pessoais que ela mantém a seu
respeito. Os data brokers são "controladores" na acepção do GDPR e
esse direito se aplica a eles por inteiro; não importa que você nunca tenha
se cadastrado com eles nem que a empresa tenha sede fora da UE, desde que
trate dados de pessoas na UE.

## O que conta como "seus dados pessoais"

Tudo o que identifica você ou pode ser associado a você: seu nome, endereços
(atuais e anteriores), números de telefone, endereços de e-mail, data de
nascimento, familiares e conhecidos, registros profissionais e de propriedade, e
qualquer perfil ou pontuação que um broker tenha construído a partir deles. Você
tem direito a que **tudo** seja apagado, e não apenas os campos mostrados em uma
página de pré-visualização.

## O que enviar

Basta um e-mail curto. Você precisa:

1. **Identificar-se**: nome completo, e-mail e (para que encontrem o registro)
   endereço postal, bem como quaisquer nomes, e-mails ou endereços anteriores
   com que um broker possa ter indexado você.
2. **Formular o pedido**: que você está exercendo seu direito ao apagamento com
   base no **artigo 17 do GDPR** e que quer que todos os dados pessoais
   que lhe dizem respeito sejam excluídos.
3. **Pedir confirmação por escrito** assim que estiver concluído.
4. Opcionalmente, invocar o **artigo 19**: o broker tem de comunicar também
   o apagamento a todas as partes a quem vendeu ou compartilhou seus dados
   (a menos que isso seja impossível ou implique um esforço desproporcional)
   e, se você pedir, tem de indicar quem são esses destinatários.

Você não precisa apresentar um motivo. "Os dados deixaram de ser necessários
para a finalidade para a qual foram coletados" e "Eu me oponho ao tratamento"
(artigo 17, n.º 1, alíneas a) e c)) se aplicam, ambos, a um broker por padrão.

O modelo `gdpr` do Delistd cobre tudo isso. Para enviá-lo você mesmo, execute
`delistd draft <broker-id>` (ou abra a página **E-mail** na interface web) e cole
o resultado no seu cliente de e-mail.

## A quem enviar

Ao endereço de privacidade ou de proteção de dados do broker. O [diretório de brokers](/pt-br/brokers/)
indica o endereço que o Delistd tem registrado para cada um; quando um broker só
aceita pedidos por meio de um formulário web ou de um portal dedicado, é esse
link que aparece. Usar o formulário deles é aceitável; o prazo legal é
o mesmo.

## Verificação de identidade

Um broker pode pedir que você confirme sua identidade antes de agir (artigo
12, n.º 6), mas o pedido tem de ser **proporcional**. Confirmar o endereço de
e-mail que eles já têm ou conferir alguns dados do seu cadastro é razoável. Uma
cópia integral do passaporte normalmente não é; se você enviar um documento de
identificação, oculte a foto, o número do documento e quaisquer campos que
não sejam necessários para corresponder ao seu registro. O prazo de um mês só é
suspenso pelo tempo que você realmente leva para responder a um pedido de
verificação proporcional.

## O que acontece a seguir

- O controlador tem **um mês** a contar do recebimento para
  responder. Pode prorrogar esse prazo por **até mais dois meses** em caso de pedidos
  realmente complexos ou numerosos, mas só se informar você da prorrogação *e do
  motivo* durante o primeiro mês. Uma simples exclusão raramente é complexa
  o suficiente para justificá-la.
- Uma resposta significa uma resposta substantiva, "feito", ou uma recusa
  fundamentada, e não uma confirmação automática de recebimento.
- Se recusarem, total ou parcialmente, têm de dizer a você **por quê**, qual exceção
  invocam e que você pode reclamar a uma autoridade de controle e recorrer
  aos tribunais.
- Não podem cobrar nenhuma taxa, a menos que o pedido seja "manifestamente
  infundado ou excessivo"; um único pedido de apagamento normal não é nenhuma
  das duas coisas.

## Exceções que um broker pode legitimamente invocar

O artigo 17, n.º 3, permite que um controlador conserve dados
*específicos* apesar do seu pedido, quando continuarem a ser necessários para:

- o exercício da liberdade de expressão e de informação;
- o cumprimento de uma obrigação legal ou de uma função de interesse público;
- fins de arquivo de interesse público, de pesquisa científica ou histórica
  ou fins estatísticos;
- o exercício, a defesa ou a declaração de direitos em um processo judicial.

No caso de um data broker, essas exceções quase nunca abrangem o próprio perfil
de marketing ou de busca de pessoas. Se alguma for invocada, peça que
identifiquem exatamente a quais dados ela se aplica e que apaguem o resto.

## "Não temos nenhum dado sobre você"

Alguns brokers, em especial as empresas de adtech, organizam seus registros
por cookies ou identificadores de dispositivos em vez do seu nome, e podem
responder que não conseguem encontrar você. Peça que confirmem por escrito que
não mantêm nenhum dado associado ao seu nome, e-mail ou endereço postal e que
apaguem tudo o que vier a corresponder posteriormente. Essa resposta escrita de
"sem dados" é, por si só, uma prova útil.

## Direitos relacionados

- **Artigo 15 (acesso)**: pergunte quais dados eles mantêm e com quem os
  compartilharam, antes ou ao mesmo tempo que um pedido de apagamento.
- **Artigo 21 (oposição)**: no tratamento para fins de marketing direto
  você pode se opor de forma absoluta, e o controlador tem de parar;
  não há exceção.

## Se ignorarem você

Veja [Quando um broker ignora você](/pt-br/guides/when-a-broker-ignores-you/).
