---
title: "Roadmap"
description: "No que o Delistd vai trabalhar a seguir, o que está em avaliação e o que já foi publicado. Temas sem datas."
---

Esta é uma lista de intenções sem datas, e nada nela é uma promessa. Ela cobre o que o projeto pretende fazer, e não fazer, ao longo do próximo ano, mais ou menos. O que já foi publicado está no [registro de alterações](/changelog/). Ideias e votos são bem-vindos nas [Discussions](https://github.com/drumandbytes/delistd/discussions).

## A seguir: versão 4.0

Uma versão principal, porque os dois pontos abaixo passam a fazer parte do [contrato de estabilidade](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**A lista de brokers como lançamento de dados.** Hoje a lista é um arquivo YAML baixado do ramo principal. O plano:

- A lista de brokers, o checklist para excluir contas e a lista de autoridades de proteção de dados são publicados como lançamentos datados, versionados e assinados. O YAML continua sendo a fonte que os colaboradores editam; a CI o compila em um pacote compacto.
- Atualizar passa a ser “baixar o novo lançamento”, com uma nota do que mudou, e não exige mais uma nova versão do app.
- Um aviso opcional de que saiu uma lista nova. Vem desativado e pergunta uma única vez. Ativá-lo significa que o app baixa um arquivo pequeno no máximo uma vez por dia, e a [página de privacidade](/pt-br/privacy/) vai informar isso. Sem ele, nada é contatado a menos que você clique no botão de atualizar.

**O servidor MCP deixa de ser experimental.** O `delistd mcp` fica estável quando estiver travado por um teste e tiver resistido a uma versão: um teste de superfície e um teste de portabilidade de esquemas fixam os nomes das ferramentas, os argumentos e os esquemas, e um job de CI o verifica com um segundo cliente. Até lá, fica fora do contrato.

## Não planejado

- **Uma versão hospedada.** Não há conta, sincronização nem telemetria, e o projeto nunca recebe seus dados. Um serviço que guardasse seus dados quebraria isso, então o Delistd continua sendo algo que você mesmo executa.
- **Qualquer coisa que entre em contato com o projeto por conta própria.** A única verificação de saída opcional no roteiro é o aviso da lista de brokers acima, e ele vem desativado por padrão.

## Em avaliação

- **Um design system.** Um conjunto documentado de componentes e tokens, uma página de guia de estilo que mostre cada um em todos os estados e uma verificação de acessibilidade na CI. A interface já tem as peças; isso as deixaria escritas e consistentes.
- **Preferências da interface.** Mais opções sobre a aparência e o comportamento da interface. Quais ainda está em aberto; conte-nos nas Discussions.
- **Mac App Store, iPhone e iPad.** Em exploração. Um app de Mac em sandbox em volta da interface web pode limitar a automação do navegador e as execuções agendadas. iPhone e iPad são mais difíceis: o iOS não deixa um app rodar em segundo plano como o Delistd monitora sua caixa de entrada, então seria outro app, não uma adaptação. Por enquanto é pesquisa. Primeiro vêm os downloads assinados e notarizados fora da loja; a loja em si continua sendo pesquisa.

## Publicado recentemente

- Cartas para o Reino Unido e Hong Kong, para que cada um dos 19 países com uma lei local de proteção de dados receba uma carta para a sua própria lei (3.7).
- Uma carta de acompanhamento quando um broker não respondeu até o prazo, incluindo uma versão turca para a KVKK, e uma opção para enviar apenas seu nome, e-mail e país.
- Respostas de outro domínio, ou de um subdomínio do próprio broker, são associadas à solicitação certa. As respostas que não correspondem a nada ficam listadas, para que você arquive uma sob um broker manualmente, no app e pelo MCP.
- Mais brokers do Reino Unido, mais três autoridades (Indonésia, Taiwan, Hong Kong) e avisos de reclamação, como as regras de envio da Turquia e do Japão, no seu idioma.
- Uma verificação de layout na CI que carrega o site e o app nos 35 idiomas e falha se um texto ficar cortado ou transbordar.
- As respostas que pedem um ID de publicidade móvel são sinalizadas, e você pode responder sem enviá-lo a mais ninguém (3.5).
- O checklist para excluir contas, com um link para a página de exclusão de cada serviço.
- Uma [demo interativa](/try/pt-br/) com dados fictícios, em 35 idiomas.
