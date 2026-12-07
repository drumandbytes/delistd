---
title: "Perguntas e respostas"
description: "Respostas diretas sobre o Delistd: o que ele faz, o que ele precisa de você, para onde vão seus dados, o que esperar dos brokers e o que preparar para uma sessão de configuração paga."
---

## O essencial

### O que o Delistd faz?

Ele envia pedidos de remoção de dados aos data brokers da sua lista, a partir do seu próprio e-mail, redigidos de acordo com o lugar onde você mora (artigo 17 do GDPR para a UE, o Reino Unido e o EEE; CCPA para a Califórnia). Lê as respostas, organiza-as e diz quais precisam de algo da sua parte. Mantém um registro do que foi enviado e quando.

### É mesmo gratuito?

Sim. A ferramenta, a lista de brokers e a documentação têm licença MIT. A [ajuda paga na configuração](/pt-br/support/) existe para quem prefere não fazer isso sozinho, e nada na ferramenta é reservado a clientes.

### Para onde vão meus dados?

Seus dados ficam no seu computador. Os pedidos seguem da sua conta de e-mail para os brokers, que é justamente o objetivo da ferramenta. Nada vai para o projeto Delistd: sem conta, sem sincronização, sem telemetria. A [página de privacidade](/pt-br/privacy/) traz os detalhes.

### Preciso de conhecimentos técnicos?

Não. O [guia passo a passo](/docs/) foi escrito para pessoas que nunca usaram uma linha de comando e leva cerca de 15 minutos. Se preferir ter alguém ao seu lado, veja a [configuração paga](/pt-br/support/).

## O que é necessário

### Do que eu preciso?

De um computador com macOS, Windows ou Linux (não é um aplicativo para celular), de um endereço de e-mail a partir do qual enviar e do seu nome e, idealmente, do seu endereço postal, porque os brokers usam esses dados para associar os pedidos aos registros.

### Por que uma senha de aplicativo e não a minha senha de sempre?

Uma senha de aplicativo é uma senha separada, de 16 caracteres, que o seu provedor cria para um único aplicativo. Ela só pode enviar e ler e-mails, e você pode excluí-la a qualquer momento. Sua senha verdadeira nunca é entregue ao Delistd. Gmail, iCloud e Fastmail funcionam assim; Outlook.com, Hotmail e Live usam um login da Microsoft; o Proton Mail precisa do aplicativo Bridge.

### Devo usar meu endereço de e-mail principal?

Pode, mas um endereço dedicado aos pedidos de remoção mantém as respostas e qualquer spam novo longe da sua caixa de entrada principal. Recomendamos um e, se quiser, criamos junto com você numa sessão de configuração.

### Não quero dar a nenhuma ferramenta acesso ao meu e-mail.

Então use a opção "enviar eu mesmo". O Delistd prepara cada e-mail e você o envia do seu próprio aplicativo de e-mail; depois ele o marca como enviado. É mais lento, e por isso muitas pessoas enviam alguns manualmente e deixam o Delistd enviar o restante.

## O que esperar

### Os brokers vão excluir tudo?

Nem todos, e ninguém pode prometer que farão isso. Alguns agem rápido, outros pedem um formulário ou um documento de identificação, outros nunca respondem. O Delistd registra o que cada um respondeu e reenvia com uma periodicidade definida, porque os brokers voltam a listar as pessoas. Se um broker ignorar o prazo, o relatório de exportação é a sua prova para uma reclamação à sua autoridade de proteção de dados. Veja [quando um broker ignora você](/pt-br/guides/when-a-broker-ignores-you/).

### Quanto tempo leva?

Pelo GDPR, um broker tem de responder em até um mês, prazo que pode ser prorrogado em casos complexos. A lei da Califórnia permite 45 dias. As respostas chegam ao longo de semanas, então o primeiro envio é o começo, não o fim.

### O Delistd descobre onde estão meus dados?

Não. Ele envia pedidos aos brokers da sua lista. Não pesquisa seus dados na web e não consegue verificar se um broker realmente excluiu alguma coisa, apenas registrar o que ele disse.

## Sessões de configuração pagas

### O que devo ter pronto para uma sessão?

- Um computador no qual você possa instalar software (macOS, Linux ou Windows).
- Uma conta de e-mail que você esteja disposto a dedicar aos pedidos de remoção, ou criamos uma juntos.
- Seu celular, se o seu provedor de e-mail enviar um código quando você faz login.
- Seu nome e o endereço postal que você quer que os brokers usem.

Você não precisa de nenhum documento de identificação nem de conhecimentos técnicos.

### O que vocês veem e o que guardam?

Durante a sessão podemos ver a sua tela. Nada é gravado. Você mesmo digita a senha da sua caixa de e-mail no seu computador, e nunca a recebemos nem mantemos qualquer acesso depois.

### Como reservo, pago e altero um agendamento?

Você recebe um orçamento com o preço final, depois combinamos um horário por e-mail e você paga com cartão. Os horários são oferecidos com pelo menos 24 horas de antecedência. Qualquer coisa mais próxima só por acordo, com um custo adicional de 10 €. Você pode mudar uma sessão sem custo, com 24 horas de aviso prévio. O texto completo está nos [termos](/support/terms/).

### Vocês oferecem uma versão hospedada?

Não, e isso é deliberado. Uma cópia hospedada implicaria guardar as credenciais da sua caixa de e-mail e seus dados pessoais. Fazer tudo no seu próprio computador mantém ambos com você.

Falta alguma coisa nesta página, ou você quer deixar umas palavras sobre como o Delistd funcionou para você? Use o [formulário de feedback no GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml) ou escreva simplesmente para [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}) se você não usa o GitHub. Se o Delistd foi útil para você, uma estrela no [GitHub](https://github.com/drumandbytes/delistd) ou um compartilhamento ajuda o projeto a chegar a mais pessoas.
