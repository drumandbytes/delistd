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

Seus dados ficam no seu computador até que você os envie a um broker. Os pedidos seguem da sua conta de e-mail para os brokers. Nada vai para o projeto Delistd: sem conta, sem sincronização, sem telemetria. A [página de privacidade](/pt-br/privacy/) traz os detalhes.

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

Então use a opção "Eu mesmo envio os e-mails". O Delistd prepara cada e-mail; você o envia do seu próprio aplicativo de e-mail e depois o marca como enviado. É mais lento, e por isso muitas pessoas enviam alguns manualmente e deixam o Delistd enviar o restante.

## O que esperar

### Os brokers vão excluir tudo?

Nem todos, e ninguém pode prometer que farão isso. Alguns agem rápido, outros pedem um formulário ou um documento de identificação, outros nunca respondem. O Delistd registra o que cada um respondeu e reenvia com uma periodicidade definida, porque os brokers voltam a listar as pessoas. Se um broker ignorar o prazo, o relatório de exportação é a sua prova para uma reclamação à sua autoridade de proteção de dados. Veja [quando um broker ignora você](/pt-br/guides/when-a-broker-ignores-you/).

### Quanto tempo leva?

Pelo GDPR, um broker tem de responder em até um mês, prazo que pode ser prorrogado em casos complexos. A lei da Califórnia permite 45 dias. As respostas chegam ao longo de semanas, então conte com novos envios.

### O Delistd descobre onde estão meus dados?

Não. Ele envia pedidos aos brokers da lista que correspondem ao seu país e às suas configurações. Não procura seus dados na web nem sabe quais brokers os têm, então muitos responderão que não têm nada, e cada um deles terá visto os dados da sua carta. Antes do seu primeiro envio, ele mostra quantas empresas são e permite reduzir o número. Ele não consegue verificar se um broker realmente apagou algo, apenas registrar o que ele respondeu.

## A lista e as cartas

### Quantos brokers há na lista?

Mais de 1.400. Com a lista inteira selecionada, o Delistd envia e-mail a mais de 800 deles e traz os links dos formulários de exclusão de mais de 200 outros, que você mesmo preenche. A maioria dos demais trata apenas de outros países ou só conhece as pessoas por cookie ou ID do dispositivo, então um pedido com o nome não encontra nada. Uma lista menor, conferida manualmente, com mais de 300 brokers está disponível por meio de `send --list verified`. O [diretório de brokers](/pt-br/brokers/) mostra todos.

### Qual carta é enviada?

A do seu país: a carta do GDPR para a UE, o EEE e o Reino Unido, e o modelo que você escolher nos demais casos. A Califórnia e o Colorado têm as suas (CCPA e Colorado Privacy Act), e cada um dos 20 países com uma lei local de proteção de dados, do Brasil, México e Argentina ao Japão, Turquia, Arábia Saudita e Singapura, recebe uma carta redigida conforme a própria lei. Veja [cartas e autoridades](/templates/).

### Quais idiomas são suportados?

A interface existe em 35 idiomas. As cartas do GDPR seguem no idioma do broker quando existe tradução (24 idiomas, incluindo o inglês), e as cartas de reclamação são redigidas em 24. Veja [idiomas](/languages/).

### A quem eu reclamo se um broker me ignorar?

À sua autoridade de proteção de dados. O Delistd lista 61 no mundo todo, e `delistd export` e `delistd complaint` usam a do seu país. Veja [quando um broker ignora você](/pt-br/guides/when-a-broker-ignores-you/).

### Posso confiar em uma resposta que diz que meus dados foram excluídos?

Só na medida em que o remetente possa ser verificado. Uma resposta que afirma sucesso ou "sem dados" só é considerada confiável para alterar o seu status se o servidor de e-mail receptor tiver atestado o remetente ou se a resposta citar a sua mensagem. Caso contrário, o Delistd a guarda, sinaliza para você ler e deixa o status como estava. Ele também não consegue confirmar que um broker realmente excluiu alguma coisa.

### Há um limite para o número de e-mails enviados?

Sim. Por padrão, 450 a cada período móvel de 24 horas, contados para toda a caixa de e-mail, então dois perfis que enviam da mesma conta compartilham esse limite. Os brokers que ainda estão dentro do período de espera são ignorados (31 dias se não responderam, 180 se confirmaram a exclusão ou não têm dados), e executar `delistd send` de novo continua de onde parou.

### Por que uma atualização da lista foi recusada?

Uma atualização da lista de brokers em que mais de 20% das entradas tenham mudado o endereço de e-mail, o link de exclusão ou o site, ou tenham sido adicionadas ou removidas, é recusada, porque a lista decide para onde seus dados pessoais são enviados. Se isso for esperado (uma grande atualização legítima também conta), execute `delistd update --force`; o botão da interface web nunca força.

## Contas que você mesmo exclui

### O Delistd exclui minha conta do Facebook, da Amazon ou do Spotify?

Não. Esses serviços não aceitam e-mails de remoção. A [lista de contas](/accounts/) tem 1.589 serviços com a página onde você exclui a conta ou pede a eliminação dos seus dados, por categoria e por país. Você mesmo abre cada link.

### Ele pode enviar um e-mail a um serviço por mim?

Para dez serviços cuja própria página diz para enviar o pedido por e-mail, sim, mas só se você ativar isso (Configurações, Lista de contas), só para contas que você marcou como suas e só depois de ler e enviar o rascunho. O endereço é fixo e vem da lista, um serviço recebe no máximo um e-mail a cada 25 dias, e a automação nunca os envia. As respostas são associadas à conta e exibidas ali.

### O que acontece com essas respostas na minha caixa de entrada?

Você escolhe: movê-las para a pasta Delistd (o padrão), marcá-las como lidas, aplicar um marcador no Gmail e deixá-las na caixa de entrada, ou deixá-las como estão.

## Segurança

### É seguro deixar a interface web rodando?

Ela só escuta em localhost e não tem login, então mantenha assim. As senhas de e-mail são criptografadas com uma chave ligada à sua máquina e podem ser protegidas por uma frase secreta. A [página de segurança](/pt-br/security/) explica o que é guardado e o que cada verificação faz.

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

Não. Uma cópia hospedada implicaria guardar as credenciais da sua caixa de e-mail e seus dados pessoais, por isso o Delistd roda no seu próprio computador.

Falta alguma coisa nesta página, ou você quer deixar umas palavras sobre como o Delistd funcionou para você? Use o [formulário de feedback no GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml) ou escreva simplesmente para [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}) se você não usa o GitHub.
