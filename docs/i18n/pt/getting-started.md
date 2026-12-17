<!-- description: Configuração passo a passo para quem utiliza a ferramenta pela primeira vez: transferir o Delistd, criar uma palavra-passe de aplicação do Gmail, executar o assistente de configuração e enviar os primeiros pedidos de remoção. -->

# Primeiros passos, passo a passo

Este guia destina-se a quem nunca usou uma linha de comandos nem uma ferramenta alojada por si. Demora cerca de 15 minutos. Se ficar bloqueado, vá para a [Resolução de problemas](#resolução-de-problemas).

O Delistd corre no seu próprio computador e não tem nenhum servidor nosso. Para onde vão os seus dados:

- **O seu fornecedor de email** (Gmail, etc.): recebe os emails que o Delistd envia e permite-lhe ler as respostas, através da sua palavra-passe de aplicação.
- **Os data brokers**: recebem os seus pedidos de remoção, que contêm o seu nome e quaisquer dados que tenha introduzido. É esse o objetivo da ferramenta. Os formulários de opt-out e as ligações de confirmação abrem também sites dos brokers.
- **GitHub**: apenas se clicar em "update broker list" (ou executar `delistd update-brokers`), e nesse caso o Delistd transfere um ficheiro público. Nenhum dos seus dados é enviado.
- **O seu agente de IA**: apenas se ativar a funcionalidade experimental [MCP](mcp.md).

Nada vai para o projeto Delistd, e não existe qualquer rastreamento ou telemetria.

## Antes de começar

Precisa de:

- Um computador com macOS, Windows ou Linux. O Delistd não é uma aplicação para telemóvel.
- Um endereço de email a partir do qual esteja disposto a enviar (o Gmail, o iCloud, o Fastmail e outros funcionam). O Delistd envia cada pedido de remoção a partir dele, pelo que as respostas dos brokers chegam à sua caixa de entrada.
- O seu nome e, se quiser que os brokers o encontrem de forma fiável, a sua morada postal.

**Não** precisa de saber programar.

## Passo 1: Decida como os emails são enviados

O Delistd pode enviar os emails por si ou entregá-los a si para que os envie pessoalmente. Escolha agora, porque isso determina o que introduz mais tarde.

| | O Delistd envia-os | Envia-os pessoalmente |
|---|---|---|
| Configuração | Um passo extra: criar uma palavra-passe de aplicação (abaixo) | Nada a configurar |
| Palavra-passe dada ao Delistd | Uma palavra-passe de aplicação, não a verdadeira | Nenhuma |
| Esforço por broker | Nenhum, totalmente automático | Abrir, rever e enviar cada email manualmente |
| Indicado para | A maioria das pessoas | Quem não quer dar a nenhuma ferramenta acesso ao email |

Se escolher "enviar eu mesmo", avance para o [Passo 5](#passo-5-execute-o-assistente-de-configuração) e selecione a opção **Skip** na página de email. Veja [Envio manual](#envio-manual) para saber como funciona.

## Passo 2: Obtenha uma palavra-passe de aplicação (Gmail)

Muitas pessoas perguntam: "Tenho de introduzir a minha palavra-passe da Google?" Não. O Delistd pede uma **palavra-passe de aplicação**, uma palavra-passe separada de 16 caracteres que a Google gera para uma única aplicação. Só pode enviar e ler correio, pode eliminá-la a qualquer momento e a sua verdadeira palavra-passe da Google continua privada.

O Delistd não usa o "Iniciar sessão com a Google" (OAuth). A Google exige para isso uma revisão da aplicação, que uma ferramenta de código aberto e alojada pelo próprio utilizador não consegue razoavelmente passar. Uma palavra-passe de aplicação é a alternativa suportada.

1. Aceda a [myaccount.google.com/security](https://myaccount.google.com/security) e inicie sessão.
2. Encontre a **Verificação em dois passos**. Se indicar **Desativada**, ative-a e siga as indicações (um número de telefone ou uma aplicação de autenticação servem). Sem ela, as palavras-passe de aplicação não estão disponíveis.
3. Abra [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Se a página disser que a definição "não está disponível para a sua conta", veja a [Resolução de problemas](#resolução-de-problemas).
4. Escreva um nome como `Delistd` e clique em **Criar**.
5. A Google mostra uma palavra-passe de 16 caracteres numa caixa amarela, como `abcd efgh ijkl mnop`. Copie-a agora. A Google não a voltará a mostrar. Os espaços não importam quando a colar no Delistd.

Mantenha essa janela aberta ou cole a palavra-passe temporariamente nalgum sítio até ao Passo 5.

Utiliza outro fornecedor? A [tabela de fornecedores](email-providers.md) indica o que cada um precisa (o iCloud e o Fastmail também usam palavras-passe de aplicação; o Proton Mail precisa da sua aplicação Bridge).

## Passo 3: Transfira o Delistd

Escolha a linha que corresponde ao seu computador.

**macOS ou Linux com Homebrew** (abra a aplicação Terminal e cole estas duas linhas):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows, ou macOS/Linux sem Homebrew:**

1. Abra a [página de Releases](https://github.com/drumandbytes/delistd/releases/latest).
2. Em **Assets**, transfira o ficheiro para o seu sistema:
   - Windows: o ficheiro que termina em `_windows_amd64.exe` (por exemplo `delistd_<version>_windows_amd64.exe`)
   - Mac com chip Apple (M1 ou mais recente): `_darwin_arm64.tar.gz`
   - Mac com chip Intel: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (ou `_arm64` em ARM)
3. Coloque-o num local fácil de encontrar, como a pasta Transferências. Num Mac ou em Linux, faça duplo clique no `.tar.gz` para o descompactar.

Não sabe que Mac tem? Menu Apple > **Acerca deste Mac**: "Chip: Apple M…" significa chip Apple, "Processador: Intel" significa Intel.

O Windows pode mostrar um ecrã azul "O Windows protegeu o seu PC" da primeira vez, porque o ficheiro não tem assinatura de código. Clique em **Mais informações** e depois em **Executar mesmo assim**. Num Mac, se aparecer a indicação de que a aplicação não pode ser aberta, veja a [Resolução de problemas](#resolução-de-problemas).

## Passo 4: Inicie o Delistd

**Windows:** faça duplo clique no `.exe` que transferiu. Abre-se uma janela preta e o navegador abre o Delistd. Deixe a janela preta aberta: fechá-la faz parar o Delistd.

**macOS (ficheiro transferido):** faça duplo clique no ficheiro `delistd` descompactado. O Terminal abre-se e o navegador abre o Delistd. Se o macOS recusar, veja a [Resolução de problemas](#resolução-de-problemas).

**macOS ou Linux com Homebrew:** abra a aplicação **Terminal** (prima Cmd+Espaço, escreva `Terminal`, prima Enter), escreva `delistd` e prima Enter.

**Linux (ficheiro transferido):** abra um terminal na pasta com o ficheiro e execute `./delistd`.

Se o navegador não abrir sozinho, abra **<http://localhost:8080>**. Este endereço só funciona no seu próprio computador. Para usar uma porta diferente, execute `delistd serve -p 3000`.

## Passo 5: Execute o assistente de configuração

A página guia-o por três ecrãs.

**1. Welcome.** Clique em **Get Started**. Se preferir outro idioma, o seletor no rodapé da página muda toda a interface (35 idiomas, veja [languages.md](languages.md)); a escolha fica guardada no seu navegador.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-pt-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-pt-light.webp" alt="Ecrã Your Information" width="420">
</picture>

**2. Your Information.** Introduza o seu nome, endereço de email e, idealmente, a sua morada e país. Os brokers usam estes dados para associar os pedidos aos registos, pelo que, quanto mais rigorosos forem, mais registos são encontrados. Isto fica no seu computador. Os campos opcionais (telefone, data de nascimento, nomes anteriores) ajudam, mas não são obrigatórios.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-pt-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-pt-light.webp" alt="Ecrã Connect Your Email com o Gmail selecionado" width="420">
</picture>

**3. Connect Your Email.**

- **Email provider:** escolha **Gmail** (ou o seu). As definições do servidor são preenchidas automaticamente. Ignore o menu **Server settings**.
- **Email address:** o seu endereço Gmail.
- **App password:** cole o código de 16 caracteres do Passo 2.
- Clique em **Continue**.

Para enviar manualmente, clique em **Skip — I'll send the emails myself**, por baixo do botão Continue, e deixe os campos vazios.

O Delistd oferece então o envio de um **email de teste** para si. Clique nessa opção, verifique a sua caixa de entrada (e a pasta de spam) e continue. Se o teste falhar, veja a [Resolução de problemas](#resolução-de-problemas).

## Passo 6: Envie os primeiros pedidos

1. Abra **Brokers** no menu superior.
2. Clique em **Send to All**. O Delistd envia até 450 emails por dia (um pouco abaixo do limite do Gmail) e continua na execução seguinte até todos os brokers terem sido contactados.
3. Deixe-o em paz durante alguns dias. O **Dashboard** mostra quem respondeu e o que precisa de si.

O **Send to All** envia email aos brokers que aceitam pedidos por email (mais de 1000 dos mais de 1300 da lista). Os restantes só aceitam um formulário de opt-out no seu próprio site; a página **Brokers** assinala-os e liga ao formulário, que preenche você mesmo.

Alguns brokers respondem com uma ligação para clicar ou um formulário para preencher. O Delistd lista-os na página **Pipeline**, para que possa ver o que precisa de si. As [respostas dos brokers](broker-replies.md) explicam o que significa cada tipo de resposta.

O seu país determina a carta. Os perfis da UE e do EEE enviam a carta RGPD, e no idioma do broker quando existe tradução. O Brasil, o México, a Argentina, a África do Sul e o Reino Unido recebem uma carta escrita para a sua própria lei (a carta do UK GDPR está em inglês), e os residentes no Colorado podem escolher a carta do Colorado Privacy Act em **Settings**. O [templates.md](templates.md) tem a lista.

Os brokers voltam a listar as pessoas com o tempo, por isso repita a cada poucas semanas. Para que o Delistd o faça automaticamente, abra **Settings > Automation** e instale a agenda.

## Envio manual

Com a opção Skip escolhida, o Delistd nunca envia nada. Na página **Brokers**, cada broker tem uma ligação **Email** que mostra a mensagem pronta a enviar, com um botão **Open in mail app**. Envie-a a partir da sua aplicação de correio habitual e depois prima **Mark sent** para que o Delistd a registe. É mais lento com mais de 1300 brokers, por isso muitas pessoas usam-no para um punhado de brokers importantes e deixam o Delistd enviar os restantes.

## Resolução de problemas

**A página "App passwords" diz que não está disponível.** A Google oculta-a quando a Verificação em dois passos está desativada, em contas com Proteção Avançada e em muitas contas de trabalho ou escolares (Google Workspace) em que o administrador a desativou. Solução: ative a Verificação em dois passos, ou use um endereço Gmail pessoal, ou use a opção Skip e envie manualmente.

**O email de teste falha com "authentication failed" ou "username and password not accepted".** A palavra-passe de aplicação foi escrita incorretamente ou revogada. Crie uma nova no Passo 2 e cole-a novamente em **Settings**. Use a palavra-passe de aplicação, não a sua palavra-passe da Google.

**O envio pára com "says the sending limit was reached".** O seu fornecedor de email impôs-lhe um limite por agora (um limite diário, ou demasiadas tentativas de início de sessão seguidas). As definições estão corretas: não volte a criar a palavra-passe de aplicação. Os limites costumam repor-se em 24 horas e o Delistd retoma onde parou na execução seguinte. Se continuar a acontecer, reduza `daily_send_limit` para abaixo do limite do seu fornecedor.

**O email de teste nunca chega.** Verifique o spam. Depois verifique a pasta **Enviados** do Gmail: se estiver lá, o envio funcionou.

**macOS: "não pode ser aberto porque a Apple não consegue verificar se contém software malicioso".** O ficheiro não está assinado. Ou clique com o botão direito sobre ele, escolha **Abrir** e volte a escolher **Abrir**, ou execute isto uma vez no Terminal, a partir da pasta onde está o ficheiro:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**O `localhost:8080` não carrega.** Certifique-se de que a janela preta ou do Terminal do Passo 4 continua aberta. Se outro programa usar a porta 8080, execute `delistd serve -p 3000` e visite `http://localhost:3000`.

**Fechei a janela e o Delistd parou.** Inicie-o novamente como no Passo 4. As suas definições e o seu histórico estão guardados e regressam.

**Prefiro não deixar uma janela aberta.** Use **Settings > Automation** para que o seu computador execute o Delistd de acordo com uma agenda, em segundo plano.

Continua bloqueado? [Abra uma issue](https://github.com/drumandbytes/delistd/issues/new) e indique que passo falhou e o que o ecrã mostrava. Nunca cole a sua palavra-passe de aplicação numa issue.

## E agora

- O separador **Accounts** indica onde eliminar a sua conta em redes sociais, lojas, aplicações de encontros e outros serviços que não aceitam emails de remoção: [account-checklist.md](account-checklist.md)
- [security.md](security.md): onde são guardados os seus dados e palavras-passe, e o que o Delistd fará e não fará com eles
- [broker-replies.md](broker-replies.md): o que fazer com cada tipo de resposta
- [multi-profile.md](multi-profile.md): enviar também em nome de um parceiro ou familiar
- [commands.md](commands.md): a referência completa de comandos e definições, para quando quiser mais controlo
