---
title: "Quando um corretor o ignora"
description: "Quando um corretor de dados ignora o seu pedido: prazos, as provas a conservar e como apresentar reclamação a uma autoridade de controlo, com o que esperar."
---

A maioria dos corretores cumpre assim que o pedido chega: o próprio pedido, e a responsabilidade que cria, faz o trabalho. Alguns não cumprem, e este é o caminho de escalada.

## 1. Conheça o prazo

- RGPD (UE/EEE): um mês a contar do dia em que o responsável pelo tratamento
  recebeu o pedido. Prorrogável até mais dois meses apenas se o tiverem
  informado disso, com os motivos, durante o primeiro mês.
- RGPD do Reino Unido: o mesmo, um mês, prorrogável por dois.
- CCPA (Califórnia): 45 dias, prorrogáveis uma vez até um total de 90 mediante
  aviso.
- Outras leis estaduais dos EUA: tipicamente 45 dias (algumas 30), muitas vezes
  com uma prorrogação.

Um "recebemos o seu e-mail" automático não é uma resposta. O prazo é
incumprido quando o período termina sem resposta substantiva, sem confirmação
do apagamento e sem recusa fundamentada.

## 2. Guarde as provas

Execute `delistd export`. Produz um único documento por corretor: o que foi enviado
e quando, uma cópia do pedido, cada resposta e a sua data, a fase atual do
processo e uma lista explícita dos responsáveis pelo tratamento que estão **fora do prazo sem
qualquer resposta substantiva**. O prazo conta a partir do primeiro envio após a última resposta substantiva do corretor; os reenvios automáticos não o reiniciam. O `--format html` imprime sem problemas para PDF, para anexar
a uma reclamação.

Uma reclamação é mais sólida se puder demonstrar:

- o pedido original (data, destinatário, texto integral);
- a prova de que foi entregue (uma mensagem sem devolução, ou uma resposta que o cite);
- qualquer confirmação de receção ou resposta parcial, com datas;
- a data em que o prazo terminou;
- no caso de uma recusa: o motivo indicado por eles, para poder explicar porque não procede.

O `delistd export` reúne tudo isto, exceto o recibo de entrega original do seu
fornecedor de correio; guarde-o também.

## 3. Escolha a autoridade de controlo correta

Ao abrigo do artigo 77.º do RGPD pode apresentar uma reclamação à autoridade de
proteção de dados do país da UE/EEE onde vive, onde trabalha ou onde ocorreu a
infração, à sua escolha. A [página das autoridades](/pt/authorities/)
lista todas elas; o `delistd export` indica também a do seu país.

- Corretores transfronteiriços: continua a apresentar reclamação à sua autoridade
  *local*. No caso de uma empresa que opera em vários países da UE, essa
  autoridade coordena-se com a autoridade "principal" do corretor ao abrigo do
  mecanismo de balcão único; não tem de descobrir qual é nem de apresentar a
  reclamação no estrangeiro.
- Alemanha: para uma reclamação contra uma empresa privada, dirija-se à autoridade de
  controlo do seu próprio estado federado (Land), não ao BfDI federal. O site do
  BfDI tem a lista das 16 autoridades estaduais.
- Reino Unido: apresente reclamação ao ICO em
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Apresente a reclamação

Todas as autoridades aceitam reclamações gratuitamente, a maioria através de um formulário em linha. Inclua:

- os seus dados de identificação e de contacto;
- o nome do corretor e (se o conhecer) a morada;
- o que pediu e quando, e que invocou o artigo 17.º;
- o que fizeram ou não fizeram, com datas;
- o PDF do `delistd export` e os seus registos de correio como anexos;
- o que pretende: uma ordem para que apaguem os seus dados e o confirmem.

Não precisa de advogado e não precisa de ter sofrido um dano específico.

## 5. O que esperar

- A autoridade tem de o informar do andamento no prazo de três meses, e pode
  contestá-la em tribunal (artigo 78.º) se ficar em silêncio ou arquivar o caso
  sem boa razão.
- Os resultados vão desde uma carta ao corretor (muitas vezes suficiente por si
  só), a uma ordem vinculativa de apagamento, a uma coima.
- A maioria das autoridades é lenta; os casos podem demorar de um a vários anos.
  Mas uma reclamação em aberto é, por si só, uma pressão sobre a empresa, e muitos
  corretores resolvem o pedido individual assim que a autoridade os contacta.

## 6. Indemnização

O artigo 82.º do RGPD confere direito a indemnização por danos materiais *ou*
imateriais (incluindo angústia) causados por uma infração. As ações seguem pelos
tribunais cíveis comuns do seu país, muitas vezes por via de um processo para
pequenos litígios. Os montantes atribuídos por um único pedido de apagamento
ignorado são modestos, mas a possibilidade existe.

## 7. noyb e vias coletivas

O [noyb.eu](https://noyb.eu) publica modelos de reclamação prontos a usar e, por
vezes, assume diretamente casos estratégicos. Alguns países permitem também que
organizações de consumidores ou de privacidade intentem ações coletivas ao abrigo
do artigo 80.º.

## 8. Estados Unidos

- Califórnia: denuncie uma empresa que não responde à California Privacy
  Protection Agency (CPPA) ou ao procurador-geral do estado.
- Outros estados: as reclamações vão para o gabinete do procurador-geral do estado;
  geralmente não existe direito de ação privada por falta de eliminação.
- DELETE Act da Califórnia: os residentes podem enviar um único pedido de
  eliminação a todos os corretores de dados registados através da plataforma DROP do
  estado ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)). Os corretores
  têm de processar pedidos desde 1 de agosto de 2026 e dispõem de 90 dias para eliminar
  após a correspondência. Utilize-a primeiro e depois pressione os corretores
  individuais que o ignorem.

---

*Nada disto constitui aconselhamento jurídico. É responsável pelo que submete a
qualquer autoridade.*
