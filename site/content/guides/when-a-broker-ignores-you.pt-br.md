---
title: "Quando um broker ignora você"
description: "Quando um data broker ignora seu pedido: prazos, as provas a guardar e como reclamar a uma autoridade de controle, com o que esperar."
---

A maioria dos brokers cumpre assim que o pedido chega: o próprio pedido, e a responsabilidade que ele cria, faz o trabalho. Alguns não cumprem, e este é o caminho de escalonamento.

## 1. Conheça o prazo

- GDPR (UE/EEE): um mês a contar do dia em que o controlador
  recebeu o pedido. Prorrogável por até mais dois meses apenas se eles tiverem
  informado você disso, com os motivos, durante o primeiro mês.
- GDPR do Reino Unido: o mesmo, um mês, prorrogável por dois.
- CCPA (Califórnia): 45 dias, prorrogáveis uma vez até um total de 90 mediante
  aviso.
- Outras leis estaduais dos EUA: tipicamente 45 dias (algumas 30), muitas vezes
  com uma prorrogação.

Um "recebemos seu e-mail" automático não é uma resposta. O prazo é
descumprido quando o período termina sem resposta substantiva, sem confirmação
do apagamento e sem recusa fundamentada.

## 2. Guarde as provas

Execute `delistd export`. Ele produz um único documento por broker: o que foi enviado
e quando, uma cópia do pedido, cada resposta e sua data, a fase atual do
processo e uma lista explícita dos controladores que estão **fora do prazo sem
nenhuma resposta substantiva**. O prazo conta a partir do primeiro envio após a última resposta substantiva do broker; os reenvios automáticos não o reiniciam. O `--format html` imprime sem problemas para PDF, para anexar
a uma reclamação.

Uma reclamação é mais sólida se você puder demonstrar:

- o pedido original (data, destinatário, texto integral);
- a prova de que foi entregue (uma mensagem sem devolução, ou uma resposta que o cite);
- qualquer confirmação de recebimento ou resposta parcial, com datas;
- a data em que o prazo terminou;
- no caso de uma recusa: o motivo indicado por eles, para que você possa explicar por que ele não procede.

O `delistd export` reúne tudo isso, exceto o comprovante de entrega original do seu
provedor de e-mail; guarde-o também.

## 3. Escolha a autoridade de controle correta

Com base no artigo 77 do GDPR, você pode apresentar uma reclamação à autoridade de
proteção de dados do país da UE/EEE onde mora, onde trabalha ou onde ocorreu a
infração, à sua escolha. A [página das autoridades](/pt-br/authorities/)
lista todas elas; o `delistd export` indica também a do seu país.

- Brokers transfronteiriços: você continua a reclamar à sua autoridade
  *local*. No caso de uma empresa que opera em vários países da UE, essa
  autoridade se coordena com a autoridade "principal" do broker por meio do
  mecanismo de balcão único; você não precisa descobrir qual é nem apresentar a
  reclamação no exterior.
- Alemanha: para uma reclamação contra uma empresa privada, dirija-se à autoridade de
  controle do seu próprio estado federado (Land), não ao BfDI federal. O site do
  BfDI tem a lista das 16 autoridades estaduais.
- Reino Unido: reclame ao ICO em
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Apresente a reclamação

Todas as autoridades aceitam reclamações gratuitamente, a maioria por meio de um formulário online. Inclua:

- seus dados de identificação e de contato;
- o nome do broker e (se você o souber) o endereço;
- o que você pediu e quando, e que invocou o artigo 17;
- o que eles fizeram ou deixaram de fazer, com datas;
- o PDF do `delistd export` e seus registros de e-mail como anexos;
- o que você pretende: uma ordem para que apaguem seus dados e confirmem isso.

Você não precisa de advogado e não precisa ter sofrido um dano específico.

## 5. O que esperar

- A autoridade tem de informar você do andamento em até três meses, e você pode
  contestá-la na Justiça (artigo 78) se ela ficar em silêncio ou arquivar o caso
  sem boa razão.
- Os resultados vão desde uma carta ao broker (muitas vezes suficiente por si
  só), passando por uma ordem vinculante de apagamento, até uma multa.
- A maioria das autoridades é lenta; os casos podem levar de um a vários anos.
  Mas uma reclamação em aberto é, por si só, uma pressão sobre a empresa, e muitos
  brokers resolvem o pedido individual assim que a autoridade os contata.

## 6. Indenização

O artigo 82 do GDPR dá direito a indenização por danos materiais *ou*
imateriais (incluindo angústia) causados por uma infração. As ações seguem pelos
tribunais cíveis comuns do seu país, muitas vezes por meio de um processo de
pequenas causas. Os valores concedidos por um único pedido de apagamento
ignorado são modestos, mas a possibilidade existe.

## 7. noyb e vias coletivas

O [noyb.eu](https://noyb.eu) publica modelos de reclamação prontos para usar e, às
vezes, assume diretamente casos estratégicos. Alguns países também permitem que
organizações de consumidores ou de privacidade ajuízem ações coletivas com base
no artigo 80.

## 8. Estados Unidos

- Califórnia: denuncie uma empresa que não responde à California Privacy
  Protection Agency (CPPA) ou ao procurador-geral do estado.
- Outros estados: as reclamações vão para o gabinete do procurador-geral do estado;
  geralmente não existe direito de ação privada por falta de exclusão.
- DELETE Act da Califórnia: os residentes podem enviar um único pedido de
  exclusão a todos os data brokers registrados por meio da plataforma DROP do
  estado ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)). Os brokers
  têm de processar pedidos desde 1º de agosto de 2026 e dispõem de 45 dias para excluir
  após a correspondência. Use-a primeiro e depois pressione os brokers
  individuais que ignorarem você.

---

*Nada disto constitui aconselhamento jurídico. Você é responsável pelo que envia a
qualquer autoridade.*
