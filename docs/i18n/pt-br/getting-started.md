<!-- description: Configuração passo a passo para quem usa a ferramenta pela primeira vez: baixar o Delistd, criar uma senha de app do Gmail, executar o assistente de configuração e enviar os primeiros pedidos de remoção. -->

# Primeiros passos, passo a passo

Este guia é para quem nunca usou uma linha de comando nem uma ferramenta hospedada por conta própria. Leva cerca de 15 minutos. Se travar em algum ponto, vá para a [Solução de problemas](#resolução-de-problemas).

O Delistd roda no seu próprio computador e não tem nenhum servidor nosso. Para onde vão os seus dados:

- **Seu provedor de e-mail** (Gmail etc.): recebe os e-mails que o Delistd envia e permite que você leia as respostas, por meio da sua senha de app.
- **Os data brokers**: recebem os seus pedidos de remoção, que contêm o seu nome e os dados que você informou. Os formulários de opt-out e os links de confirmação também abrem sites dos brokers. Todo broker para o qual você escreve os recebe, inclusive os que no fim não têm nada sobre você.
- **GitHub**: apenas se você clicar em "Atualizar lista de brokers" (ou executar `delistd update-brokers`), e nesse caso o Delistd baixa um arquivo público. Nenhum dado seu é enviado.
- **Seu agente de IA**: apenas se você ativar o recurso experimental [MCP](mcp.md).

Nada vai para o projeto Delistd, e não há nenhum rastreamento nem telemetria.

## Antes de começar

Você precisa de:

- Um computador com macOS, Windows ou Linux. O Delistd não é um aplicativo para celular.
- Um endereço de e-mail a partir do qual você aceite enviar (Gmail, iCloud, Fastmail e outros funcionam). O Delistd envia cada pedido de remoção a partir dele, e por isso as respostas dos brokers chegam à sua caixa de entrada.
- Seu nome e, se quiser que os brokers encontrem você de forma confiável, seu endereço postal.

Você **não** precisa saber programar.

## Passo 1: Decida como os e-mails são enviados

O Delistd pode enviar os e-mails por você ou entregá-los a você para que os envie pessoalmente. Escolha agora, porque isso determina o que você informa depois.

| | O Delistd os envia | Você os envia pessoalmente |
|---|---|---|
| Configuração | Um passo extra: criar uma senha de app (abaixo) | Nada a configurar |
| Senha dada ao Delistd | Uma senha de app, não a verdadeira | Nenhuma |
| Esforço por broker | Nenhum para enviar; algumas respostas precisam de você | Abrir, revisar e enviar cada e-mail manualmente |
| Indicado para | A maioria das pessoas | Quem não quer dar a nenhuma ferramenta acesso ao e-mail |

Se você escolher "enviar por conta própria", pule para o [Passo 5](#passo-5-execute-o-assistente-de-configuração) e selecione a opção **Pular** na página de e-mail. Veja [Envio manual](#envio-manual) para saber como funciona.

## Passo 2: Obtenha uma senha de app (Gmail)

Muita gente pergunta: "Preciso informar a minha senha do Google?" Não. O Delistd pede uma **senha de app**, uma senha separada de 16 caracteres que o Google gera para um único aplicativo. Ela só pode enviar e ler e-mails, você pode excluí-la a qualquer momento e a sua verdadeira senha do Google continua privada.

O Delistd não usa o "Fazer login com o Google" (OAuth). O Google exige para isso uma revisão do aplicativo, que uma ferramenta de código aberto e hospedada pelo próprio usuário não consegue razoavelmente passar. Uma senha de app é a alternativa suportada.

1. Acesse [myaccount.google.com/security](https://myaccount.google.com/security) e faça login.
2. Encontre a **Verificação em duas etapas**. Se estiver como **Desativada**, ative-a e siga as instruções (um número de telefone ou um app autenticador servem). Sem ela, as senhas de app não ficam disponíveis.
3. Abra [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Se a página disser que a configuração "não está disponível para a sua conta", veja a [Solução de problemas](#resolução-de-problemas).
4. Digite um nome como `Delistd` e clique em **Criar**.
5. O Google mostra uma senha de 16 caracteres em uma caixa amarela, como `abcd efgh ijkl mnop`. Copie-a agora. O Google não vai mostrá-la de novo. Os espaços não importam quando você colar no Delistd.

Mantenha essa janela aberta ou cole a senha temporariamente em algum lugar até o Passo 5.

Usa outro provedor? A [tabela de provedores](email-providers.md) mostra o que cada um precisa (o iCloud e o Fastmail também usam senhas de app; o Proton Mail precisa do aplicativo Bridge).

## Passo 3: Baixe o Delistd

Escolha a linha que corresponde ao seu computador.

**macOS ou Linux com Homebrew** (abra o app Terminal e cole estas duas linhas):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows, ou macOS/Linux sem Homebrew:**

1. Abra a [página de Releases](https://github.com/drumandbytes/delistd/releases/latest).
2. Em **Assets**, baixe o arquivo para o seu sistema:
   - Windows: o arquivo que termina em `_windows_amd64.exe` (por exemplo `delistd_<version>_windows_amd64.exe`)
   - Mac com chip Apple (M1 ou mais recente): `_darwin_arm64.tar.gz`
   - Mac com chip Intel: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (ou `_arm64` em ARM)
3. Coloque-o em um local fácil de achar, como a pasta Downloads. No Mac ou no Linux, dê um duplo clique no `.tar.gz` para descompactá-lo.

Não sabe qual Mac você tem? Menu Apple > **Sobre este Mac**: "Chip: Apple M…" significa chip Apple, "Processador: Intel" significa Intel.

O Windows pode mostrar uma tela azul "O Windows protegeu o seu PC" na primeira vez, porque o arquivo não tem assinatura de código. Clique em **Mais informações** e depois em **Executar assim mesmo**. No Mac, se aparecer o aviso de que o app não pode ser aberto, veja a [Solução de problemas](#resolução-de-problemas).

## Passo 4: Inicie o Delistd

**Windows:** dê um duplo clique no `.exe` que você baixou. Uma janela preta se abre e o navegador abre o Delistd. Deixe a janela preta aberta: fechá-la faz o Delistd parar.

**macOS (arquivo baixado):** dê um duplo clique no arquivo `delistd` descompactado. O Terminal se abre e o navegador abre o Delistd. Se o macOS recusar, veja a [Solução de problemas](#resolução-de-problemas).

**macOS ou Linux com Homebrew:** abra o app **Terminal** (pressione Cmd+Espaço, digite `Terminal`, pressione Enter), digite `delistd` e pressione Enter.

**Linux (arquivo baixado):** abra um terminal na pasta com o arquivo e execute `./delistd`.

Se o navegador não abrir sozinho, abra **<http://localhost:8080>**. Esse endereço só funciona no seu próprio computador. Para usar uma porta diferente, execute `delistd serve -p 3000`.

## Passo 5: Execute o assistente de configuração

A página guia você por três telas.

**1. Bem-vindo.** Clique em **Começar**. Se preferir outro idioma, o seletor no rodapé da página troca toda a interface (35 idiomas, veja [languages.md](languages.md)); a escolha fica salva no seu navegador.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-pt-br-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-pt-br-light.webp" alt="Tela Suas informações" width="420">
</picture>

**2. Suas informações.** Informe seu nome, endereço de e-mail e, idealmente, seu endereço e país. Os brokers usam esses dados para associar os pedidos aos registros, e por isso, quanto mais precisos forem, mais registros são encontrados. Isso fica no seu computador. Os campos opcionais (telefone, data de nascimento, nomes anteriores) ajudam, mas não são obrigatórios. Cada empresa para a qual você escreve recebe os campos preenchidos, então os opcionais envolvem uma escolha.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-pt-br-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-pt-br-light.webp" alt="Tela Conecte seu e-mail com o Gmail selecionado" width="420">
</picture>

**3. Conecte seu e-mail.**

- **Provedor de e-mail:** escolha **Gmail** (ou o seu). As configurações do servidor são preenchidas automaticamente. Ignore o menu **Configurações do servidor**.
- **Endereço de e-mail:** seu endereço do Gmail.
- **Senha de aplicativo:** cole o código de 16 caracteres do Passo 2.
- Clique em **Continuar**.

Para enviar manualmente, clique em **Pular — vou enviar os e-mails por conta própria**, abaixo do botão Continuar, e deixe os campos vazios.

O Delistd então oferece o envio de um **e-mail de teste** para você. Clique nessa opção, confira sua caixa de entrada (e a pasta de spam) e continue. Se o teste falhar, veja a [Solução de problemas](#resolução-de-problemas).

## Passo 6: Envie os primeiros pedidos

1. Abra **Brokers** no menu superior. Leia **Antes do seu primeiro envio**: mostra quantas empresas receberiam um e-mail e quais dos seus dados vão em cada carta. O Delistd não sabe quais delas têm seus dados: muitas responderão que não têm nada, e um e-mail enviado não pode ser recuperado.
2. Escolha quem recebe seus pedidos, marque se quiser “Enviar apenas os dados necessários para encontrar meus registros” e clique em **Salvar e permitir o envio**. Para ver antes, abra **Filtros de envio avançados** e clique em **Pré-visualizar Enviar a todos**.
3. Clique em **Enviar a todos**. Primeiro é pedido que você confirme quantas empresas receberão um e-mail agora. O Delistd envia até 450 e-mails por dia (um pouco abaixo do limite do Gmail) e continua na execução seguinte até todos os brokers terem sido contatados.
4. Deixe-o em paz por alguns dias. O **Painel** mostra quem respondeu e o que precisa de você.

O **Enviar a todos** envia e-mail aos brokers que aceitam pedidos por e-mail (mais de 1000 dos mais de 1400 da lista). Os demais só aceitam um formulário de opt-out no próprio site; a página **Brokers** os marca e aponta o formulário, que você mesmo preenche.

Alguns brokers respondem com um link para clicar ou um formulário para preencher. O Delistd os lista na página **Fluxo**, para você ver o que precisa de você. As [respostas dos brokers](broker-replies.md) explicam o que significa cada tipo de resposta.

Seu país determina a carta. Perfis da UE e do EEE enviam a carta do GDPR, e no idioma do broker quando existe tradução. Os 20 países com carta de lei local, do Reino Unido, Brasil e México à Turquia, Arábia Saudita e Singapura, recebem uma carta escrita para a própria lei (a carta do UK GDPR está em inglês), e moradores do Colorado podem escolher a carta do Colorado Privacy Act em **Configurações**. O [templates.md](templates.md) traz a lista.

Os brokers voltam a listar as pessoas com o tempo, por isso repita a cada poucas semanas. Para que o Delistd faça isso automaticamente, abra **Configurações > Automação** e instale o agendamento.

## Envio manual

Com a opção Pular escolhida, o Delistd nunca envia nada. Na página **Brokers**, cada broker tem um link **E-mail** que mostra a mensagem pronta para enviar, com um botão **Abrir no aplicativo de e-mail**. Envie-a a partir do seu aplicativo de e-mail de costume e depois pressione **Marcar como enviado** para que o Delistd a registre. É mais lento com mais de 1400 brokers, por isso muita gente usa isso para um punhado de brokers importantes e deixa o Delistd enviar o restante.

## Solução de problemas

**A página "App passwords" diz que não está disponível.** O Google a oculta quando a Verificação em duas etapas está desativada, em contas com Proteção Avançada e em muitas contas de trabalho ou escola (Google Workspace) em que o administrador a desativou. Solução: ative a Verificação em duas etapas, ou use um endereço pessoal do Gmail, ou use a opção Pular e envie manualmente.

**O e-mail de teste falha com "authentication failed" ou "username and password not accepted".** A senha de app foi digitada errado ou revogada. Crie uma nova no Passo 2 e cole-a de novo em **Configurações**. Use a senha de app, não a sua senha do Google.

**O envio para com "says the sending limit was reached".** Seu provedor de e-mail impôs um limite por enquanto (um limite diário, ou tentativas de login demais seguidas). As configurações estão corretas: não crie a senha de app de novo. Os limites costumam ser zerados em 24 horas e o Delistd retoma de onde parou na execução seguinte. Se continuar acontecendo, reduza `daily_send_limit` para abaixo do limite do seu provedor.

**O e-mail de teste nunca chega.** Confira o spam. Depois confira a pasta **Enviados** do Gmail: se estiver lá, o envio funcionou.

**macOS: "não pode ser aberto porque a Apple não pode verificar se contém software malicioso".** O arquivo não está assinado. Clique nele com o botão direito, escolha **Abrir** e escolha **Abrir** de novo, ou execute isto uma vez no Terminal, a partir da pasta onde está o arquivo:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**O `localhost:8080` não carrega.** Confirme que a janela preta ou do Terminal do Passo 4 continua aberta. Se outro programa usar a porta 8080, execute `delistd serve -p 3000` e acesse `http://localhost:3000`.

**Fechei a janela e o Delistd parou.** Inicie-o de novo como no Passo 4. Suas configurações e seu histórico estão salvos e voltam.

**Prefiro não deixar uma janela aberta.** Use **Configurações > Automação** para que o seu computador execute o Delistd de acordo com um agendamento, em segundo plano.

Continua travado? [Abra uma issue](https://github.com/drumandbytes/delistd/issues/new) e diga em qual passo falhou e o que a tela mostrava. Nunca cole a sua senha de app em uma issue.

## E agora

- A aba **Contas** lista onde excluir sua conta em redes sociais, lojas, apps de relacionamento e outros serviços que não aceitam e-mails de remoção: [account-checklist.md](account-checklist.md)
- [security.md](security.md): onde seus dados e senhas ficam guardados, e o que o Delistd fará e não fará com eles
- [broker-replies.md](broker-replies.md): o que fazer com cada tipo de resposta
- [multi-profile.md](multi-profile.md): enviar também em nome de um parceiro ou familiar
- [commands.md](commands.md): a referência completa de comandos e configurações, para quando você quiser mais controle
