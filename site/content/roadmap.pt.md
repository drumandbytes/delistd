---
title: "Roteiro"
description: "No que o Delistd vai trabalhar a seguir, o que está a ser considerado e o que já foi publicado. Temas sem datas."
---

Esta é uma lista de intenções sem datas, e nada nela é uma promessa. Abrange o que o projeto pretende fazer, e não fazer, ao longo do próximo ano, mais ou menos. O que já foi publicado está no [registo de alterações](/changelog/). Ideias e votos são bem-vindos nas [Discussions](https://github.com/drumandbytes/delistd/discussions).

## A seguir: versão 4.0

Uma versão principal, porque os dois pontos abaixo passam a fazer parte do [contrato de estabilidade](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**A lista de corretores como lançamento de dados.** Hoje a lista é um ficheiro YAML obtido do ramo principal. O plano:

- A lista de corretores, a lista para eliminar contas e a lista de autoridades de proteção de dados são publicadas como lançamentos datados, numerados e assinados. O YAML continua a ser a fonte que os colaboradores editam; a CI compila-o num pacote compacto.
- Atualizar passa a ser «obter o novo lançamento», com uma nota do que mudou, e já não precisa de uma nova versão da aplicação.
- Um aviso opcional de que saiu uma lista nova. Vem desativado e pergunta uma só vez. Ativá-lo significa que a aplicação obtém um ficheiro pequeno no máximo uma vez por dia, e a [página de privacidade](/pt/privacy/) vai dizê-lo. Sem ele, nada é contactado a menos que prima o botão de atualizar.

**O servidor MCP deixa de ser experimental.** `delistd mcp` fica estável quando estiver bloqueado por um teste e tiver resistido a uma versão: um teste de superfície e um teste de portabilidade de esquemas fixam os nomes das ferramentas, os argumentos e os esquemas, e uma tarefa de CI verifica-o com um segundo cliente. Até lá fica fora do contrato.

## Não planeado

- **Uma versão alojada.** Não há conta, sincronização nem telemetria, e o projeto nunca recebe os seus dados. Um serviço que guardasse os seus dados quebraria isso, por isso o Delistd continua a ser algo que executa por sua conta.
- **Qualquer coisa que contacte o projeto por iniciativa própria.** A única verificação de saída opcional no roteiro é o aviso da lista de corretores acima, e vem desativado por predefinição.

## Em consideração

- **Um sistema de design.** Um conjunto documentado de componentes e tokens, uma página de guia de estilo que mostre cada um em todos os estados e uma verificação de acessibilidade na CI. A interface já tem as peças; isto deixá-las-ia escritas e coerentes.
- **Preferências da interface.** Mais escolhas sobre o aspeto e o comportamento da interface. Quais ainda está em aberto; diga-nos nas Discussions.
- **Mac App Store, iPhone e iPad.** Em exploração. Uma app de Mac em ambiente isolado em torno da interface web pode limitar a automatização do navegador e as execuções agendadas. iPhone e iPad são mais difíceis: o iOS não deixa uma app correr em segundo plano como o Delistd vigia a sua caixa de correio, por isso seria outra app, não uma adaptação. Por agora é investigação. Primeiro vêm as transferências assinadas e notarizadas fora da loja; a loja em si continua a ser investigação.

## Publicado recentemente

- Cartas para o Reino Unido e Hong Kong, para que cada um dos 19 países com uma lei local de proteção de dados receba uma carta para a sua própria lei (3.7).
- Uma carta de seguimento quando um corretor não respondeu até ao prazo, incluindo uma versão turca para a KVKK, e uma opção para enviar apenas o seu nome, e-mail e país.
- As respostas de outro domínio, ou de um subdomínio do próprio corretor, são associadas ao pedido certo. As respostas que não correspondem a nada ficam listadas, para que possa arquivar uma num corretor à mão, na app e através do MCP.
- Mais corretores do Reino Unido, mais três autoridades (Indonésia, Taiwan, Hong Kong) e avisos de queixa, como as regras de apresentação turcas e japonesas, na sua língua.
- Uma verificação de disposição na CI que carrega o site e a app nas 35 línguas e falha se um texto ficar cortado ou transbordar.
- As respostas que pedem um identificador publicitário móvel são assinaladas, e pode responder sem o enviar a mais ninguém (3.5).
- A lista para eliminar contas, com uma ligação para a página de eliminação de cada serviço.
- Uma [demonstração interativa](/try/pt/) com dados fictícios, em 35 idiomas.
