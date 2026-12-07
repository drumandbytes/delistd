---
title: "Perguntas e respostas"
description: "Respostas diretas sobre o Delistd: o que faz, o que precisa de si, para onde vão os seus dados, o que esperar dos brokers e o que preparar para uma sessão de configuração paga."
---

## O essencial

### O que faz o Delistd?

Envia pedidos de remoção de dados aos data brokers da sua lista, a partir do seu próprio email, redigidos de acordo com o local onde vive (artigo 17.º do RGPD para a UE, o Reino Unido e o EEE; CCPA para a Califórnia). Lê as respostas, organiza-as e diz-lhe quais precisam de algo da sua parte. Mantém um registo do que foi enviado e quando.

### É mesmo gratuito?

Sim. A ferramenta, a lista de brokers e a documentação têm licença MIT. A [ajuda paga na configuração](/pt/support/) existe para quem prefere não o fazer sozinho, e nada na ferramenta é reservado a clientes.

### Para onde vão os meus dados?

Os seus dados ficam no seu computador. Os pedidos seguem da sua conta de email para os brokers, que é precisamente o objetivo da ferramenta. Nada vai para o projeto Delistd: sem conta, sem sincronização, sem telemetria. A [página de privacidade](/pt/privacy/) tem os pormenores.

### Preciso de conhecimentos técnicos?

Não. O [guia passo a passo](/docs/) foi escrito para pessoas que nunca usaram uma linha de comandos e demora cerca de 15 minutos. Se preferir ter alguém consigo, veja a [configuração paga](/pt/support/).

## O que é necessário

### De que preciso?

De um computador com macOS, Windows ou Linux (não é uma aplicação para telemóvel), de um endereço de email a partir do qual enviar e do seu nome e, idealmente, da sua morada postal, porque os brokers usam esses dados para associar os pedidos aos registos.

### Porquê uma palavra-passe de aplicação e não a minha palavra-passe habitual?

Uma palavra-passe de aplicação é uma palavra-passe separada, de 16 caracteres, que o seu fornecedor cria para uma única aplicação. Só pode enviar e ler correio e pode eliminá-la a qualquer momento. A sua palavra-passe verdadeira nunca é dada ao Delistd. O Gmail, o iCloud e o Fastmail funcionam assim; o Outlook.com, o Hotmail e o Live usam um início de sessão Microsoft; o Proton Mail precisa da aplicação Bridge.

### Devo usar o meu endereço de email principal?

Pode, mas um endereço dedicado aos pedidos de remoção mantém as respostas e qualquer spam novo longe da sua caixa de entrada principal. Recomendamos um e, se quiser, criamo-lo consigo numa sessão de configuração.

### Não quero dar a nenhuma ferramenta acesso ao meu email.

Então use a opção "enviar eu mesmo". O Delistd prepara cada email e envia-o a partir da sua própria aplicação de correio e depois marca-o como enviado. É mais lento, e é por isso que muitas pessoas enviam alguns à mão e deixam o Delistd enviar os restantes.

## O que esperar

### Os brokers vão eliminar tudo?

Nem todos, e ninguém pode prometer que o farão. Alguns agem depressa, outros pedem um formulário ou um documento de identificação, outros nunca respondem. O Delistd regista o que cada um respondeu e volta a enviar com uma periodicidade definida, porque os brokers voltam a listar as pessoas. Se um broker ignorar o prazo, o relatório de exportação é a sua prova para uma queixa à sua autoridade de proteção de dados. Veja [quando um broker o ignora](/pt/guides/when-a-broker-ignores-you/).

### Quanto tempo demora?

Ao abrigo do RGPD, um broker tem de responder no prazo de um mês, que pode ser prorrogado em casos complexos. A lei da Califórnia permite 45 dias. As respostas chegam ao longo de semanas, pelo que o primeiro envio é o princípio, não o fim.

### O Delistd descobre onde estão os meus dados?

Não. Envia pedidos aos brokers da sua lista. Não pesquisa na web os seus dados e não consegue verificar se um broker realmente eliminou alguma coisa, apenas registar o que ele disse.

## Sessões de configuração pagas

### O que devo ter pronto para uma sessão?

- Um computador no qual possa instalar software (macOS, Linux ou Windows).
- Uma conta de email que esteja disposto a dedicar aos pedidos de remoção, ou criamos uma em conjunto.
- O seu telemóvel, se o seu fornecedor de email enviar um código quando inicia sessão.
- O seu nome e a morada postal que quer que os brokers usem.

Não precisa de nenhum documento de identificação nem de conhecimentos técnicos.

### O que veem e o que guardam?

Durante a sessão podemos ver o seu ecrã. Nada é gravado. É o próprio que escreve a palavra-passe da sua caixa de correio no seu computador, e nunca a recebemos nem mantemos qualquer acesso depois.

### Como reservo, pago e altero uma marcação?

Recebe um orçamento com o preço final, depois combinamos um horário por email e paga com cartão. Os horários são oferecidos com pelo menos 24 horas de antecedência. Qualquer coisa mais próxima só por acordo, com um custo adicional de 10 €. Pode mudar uma sessão sem custos, com 24 horas de aviso prévio. O texto completo está nos [termos](/support/terms/).

### Oferecem uma versão alojada?

Não, e isso é deliberado. Uma cópia alojada implicaria guardar as credenciais da sua caixa de correio e os seus dados pessoais. Fazê-lo no seu próprio computador mantém ambos consigo.

Falta alguma coisa nesta página, ou quer deixar umas palavras sobre como o Delistd funcionou para si? Use o [formulário de feedback no GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml) ou escreva simplesmente para [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}) se não usar o GitHub. Se o Delistd lhe foi útil, uma estrela no [GitHub](https://github.com/drumandbytes/delistd) ou uma partilha ajuda-o a chegar a mais pessoas.
