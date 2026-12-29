---
title: "Perguntas e respostas"
description: "Respostas diretas sobre o Delistd: o que faz, o que precisa de si, para onde vão os seus dados, o que esperar dos corretores de dados e o que preparar para uma sessão de configuração paga."
---

## O essencial

### O que faz o Delistd?

Envia pedidos de remoção de dados aos corretores de dados da sua lista, a partir da sua própria conta de e-mail, redigidos de acordo com o local onde vive (artigo 17.º do RGPD para a UE, o Reino Unido e o EEE; CCPA para a Califórnia). Lê as respostas, organiza-as e diz-lhe quais precisam de algo da sua parte. Mantém um registo do que foi enviado e quando.

### É mesmo gratuito?

Sim. A ferramenta, a lista de corretores e a documentação têm licença MIT. A [ajuda paga na configuração](/pt/support/) existe para quem prefere não o fazer sozinho, e nada na ferramenta é reservado a clientes.

### Para onde vão os meus dados?

Os seus dados ficam no seu computador até os enviar a um corretor. Os pedidos seguem da sua conta de e-mail para os corretores. Nada vai para o projeto Delistd: sem conta, sem sincronização, sem telemetria. A [página de privacidade](/pt/privacy/) tem os pormenores.

### Preciso de conhecimentos técnicos?

Não. O [guia passo a passo](/docs/) foi escrito para pessoas que nunca usaram uma linha de comandos e demora cerca de 15 minutos. Se preferir ter alguém consigo, veja a [configuração paga](/pt/support/).

## O que é necessário

### De que preciso?

De um computador com macOS, Windows ou Linux (não é uma aplicação para telemóvel), de um endereço de e-mail a partir do qual enviar e do seu nome e, idealmente, da sua morada postal, porque os corretores usam esses dados para associar os pedidos aos registos.

### Porquê uma palavra-passe de aplicação e não a minha palavra-passe habitual?

Uma palavra-passe de aplicação é uma palavra-passe separada, de 16 caracteres, que o seu fornecedor cria para uma única aplicação. Só pode enviar e ler correio e pode eliminá-la a qualquer momento. A sua palavra-passe verdadeira nunca é dada ao Delistd. O Gmail, o iCloud e o Fastmail funcionam assim; o Outlook.com, o Hotmail e o Live usam um início de sessão Microsoft; o Proton Mail precisa da aplicação Bridge.

### Devo usar o meu endereço de e-mail principal?

Pode, mas um endereço dedicado aos pedidos de remoção mantém as respostas e qualquer spam novo longe da sua caixa de entrada principal. Recomendamos um e, se quiser, criamo-lo consigo numa sessão de configuração.

### Não quero dar a nenhuma ferramenta acesso ao meu e-mail.

Então use a opção "Envio eu próprio os e-mails". O Delistd prepara cada e-mail; é o utilizador que o envia a partir da sua própria aplicação de correio e que depois o marca como enviado. É mais lento, e é por isso que muitas pessoas enviam alguns à mão e deixam o Delistd enviar os restantes.

## O que esperar

### Os corretores vão eliminar tudo?

Nem todos, e ninguém pode prometer que o farão. Alguns agem depressa, outros pedem um formulário ou um documento de identificação, outros nunca respondem. O Delistd regista o que cada um respondeu e volta a enviar com uma periodicidade definida, porque os corretores voltam a listar as pessoas. Se um corretor ignorar o prazo, o relatório de exportação é a sua prova para uma reclamação à sua autoridade de proteção de dados. Veja [quando um corretor o ignora](/pt/guides/when-a-broker-ignores-you/).

### Quanto tempo demora?

Ao abrigo do RGPD, um corretor tem de responder no prazo de um mês, que pode ser prorrogado em casos complexos. A lei da Califórnia permite 45 dias. As respostas chegam ao longo de semanas, por isso conte com novos envios.

### O Delistd descobre onde estão os meus dados?

Não. Envia pedidos aos corretores da sua lista que correspondem ao seu país e às suas definições. Não procura os seus dados na web nem sabe que corretores os têm, por isso muitos responderão que não têm nada, e cada um deles terá visto os dados da sua carta. Antes do seu primeiro envio, mostra quantas empresas são e permite reduzi-las. Não consegue verificar se um corretor apagou mesmo alguma coisa, apenas registar o que respondeu.

## A lista e as cartas

### Quantos corretores há na lista?

Mais de 1400. Com toda a lista selecionada, o Delistd envia e-mail a mais de 800 deles e indica as ligações para os formulários de exclusão de mais de 200 outros, que são preenchidos pelo próprio utilizador. A maioria dos restantes trata apenas de outros países ou só conhece as pessoas por cookie ou identificador do dispositivo, pelo que um pedido com o nome não encontra nada. Uma lista mais pequena, verificada à mão, com mais de 300 corretores está disponível através de `send --list verified`. O [diretório de corretores](/pt/brokers/) mostra todos.

### Que carta é enviada?

A do seu país: a carta do RGPD para a UE, o EEE e o Reino Unido, e o modelo que escolher nos restantes casos. A Califórnia e o Colorado têm as suas (CCPA e Colorado Privacy Act), e cada um dos 20 países com uma lei local de proteção de dados, do Brasil, México e Argentina ao Japão, Turquia, Arábia Saudita e Singapura, recebe uma carta redigida segundo a sua própria lei. Veja [cartas e autoridades](/templates/).

### Que idiomas são suportados?

A interface existe em 35 idiomas. As cartas do RGPD seguem no idioma do corretor quando existe tradução (24 idiomas, incluindo o inglês), e as cartas de reclamação são redigidas em 24. Veja [idiomas](/languages/).

### A quem apresento reclamação se um corretor me ignorar?

À sua autoridade de proteção de dados. O Delistd lista 61 em todo o mundo, e `delistd export` e `delistd complaint` usam a do seu país. Veja [quando um corretor o ignora](/pt/guides/when-a-broker-ignores-you/).

### Posso confiar numa resposta que diz que os meus dados foram eliminados?

Só na medida em que o remetente possa ser verificado. Uma resposta que afirma sucesso ou "sem dados detidos" só é considerada fiável para alterar o seu estado se o servidor de correio recetor tiver garantido o remetente ou se a resposta citar a sua mensagem. Caso contrário, o Delistd guarda-a, assinala-a para que a leia e deixa o estado como estava. Também não consegue confirmar que um corretor eliminou realmente alguma coisa.

### Há um limite para o número de e-mails enviados?

Sim. Por predefinição, 450 em cada período deslizante de 24 horas, contados para toda a caixa de correio, pelo que dois perfis que enviam da mesma conta o partilham. Os corretores que ainda estão dentro do período de espera são ignorados (31 dias se não responderam, 180 se confirmaram a eliminação ou não têm dados), e voltar a executar `delistd send` continua onde parou.

### Porque foi recusada uma atualização da lista?

Uma atualização da lista de corretores em que mais de 20 % das entradas tenham mudado o endereço de e-mail, a ligação de exclusão ou o sítio web, ou tenham sido adicionadas ou removidas, é recusada, porque a lista decide para onde os seus dados pessoais são enviados. Se for esperado (uma grande atualização legítima também conta), execute `delistd update --force`; o botão da interface web nunca força.

## Contas que o próprio utilizador elimina

### O Delistd elimina a minha conta do Facebook, da Amazon ou do Spotify?

Não. Esses serviços não aceitam e-mails de remoção. A [lista de contas](/accounts/) tem 1589 serviços com a página onde elimina a conta ou pede o apagamento dos seus dados, por categoria e por país. Cada ligação é aberta por si.

### Pode enviar um e-mail a um serviço por mim?

Para dez serviços cuja própria página indica que o pedido se faz por e-mail, sim, mas só se o ativar (Definições, Lista de contas), só para contas que marcou como suas e só depois de ler e enviar o rascunho. O endereço é fixo e vem da lista, um serviço recebe no máximo um e-mail a cada 25 dias, e a automação nunca os envia. As respostas são associadas à conta e mostradas aí.

### O que acontece a essas respostas na minha caixa de entrada?

A escolha é sua: movê-las para a pasta Delistd (a predefinição), marcá-las como lidas, pôr-lhes uma etiqueta no Gmail e deixá-las na caixa de entrada, ou deixá-las como estão.

## Segurança

### É seguro deixar a interface web a correr?

Só escuta em localhost e não tem início de sessão, por isso mantenha-a assim. As palavras-passe de correio são cifradas com uma chave associada ao seu computador e podem ser protegidas por uma frase-passe. A [página de segurança](/pt/security/) explica o que é guardado e o que faz cada verificação.

## Sessões de configuração pagas

### O que devo ter pronto para uma sessão?

- Um computador no qual possa instalar software (macOS, Linux ou Windows).
- Uma conta de e-mail que esteja disposto a dedicar aos pedidos de remoção, ou criamos uma em conjunto.
- O seu telemóvel, se o seu fornecedor de e-mail enviar um código quando inicia sessão.
- O seu nome e a morada postal que quer que os corretores usem.

Não precisa de nenhum documento de identificação nem de conhecimentos técnicos.

### O que veem e o que guardam?

Durante a sessão podemos ver o seu ecrã. Nada é gravado. É o próprio que escreve a palavra-passe da sua caixa de correio no seu computador, e nunca a recebemos nem mantemos qualquer acesso depois.

### Como reservo, pago e altero uma marcação?

Recebe um orçamento com o preço final, depois combinamos um horário por e-mail e paga com cartão. Os horários são oferecidos com pelo menos 24 horas de antecedência. Qualquer coisa mais próxima só por acordo, com um custo adicional de 10 €. Pode mudar uma sessão sem custos, com 24 horas de aviso prévio. O texto completo está nos [termos](/support/terms/).

### Oferecem uma versão alojada?

Não. Uma cópia alojada implicaria guardar as credenciais da sua caixa de correio e os seus dados pessoais, por isso o Delistd funciona no seu próprio computador.

Falta alguma coisa nesta página, ou quer deixar umas palavras sobre como o Delistd funcionou para si? Use o [formulário de feedback no GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml) ou escreva simplesmente para [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}) se não usar o GitHub.
