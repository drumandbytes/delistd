---
title: "Como sair dos corretores de dados de publicidade"
description: "A longa cauda de corretores de publicidade e de enriquecimento de dados que compram e vendem os identificadores do seu dispositivo e os seus contactos, e porque é que um único e-mail bem redigido cobre a maioria deles."
---

A maioria das empresas do [diretório de corretores](/pt/brokers/) não são sites de
pesquisa de pessoas; são **corretores de publicidade e de enriquecimento de
dados**: compram, enriquecem e revendem perfis de marketing (interesses,
intenção de compra, localização aproximada, atributos do agregado familiar) a
anunciantes e a outras empresas de dados.

Raramente têm uma página sofisticada de "remover-me". Mas aplicam-se as mesmas
leis, e o mesmo e-mail funciona para quase todos.

## A abordagem

Envie a cada um deles um pedido de apagamento ao abrigo do RGPD (UE/EEE) ou um
pedido de eliminação ao abrigo do CCPA (Califórnia). O Delistd faz isto em
massa: é para isso que serve o `delistd send`, ou pode enviá-los manualmente com
`delistd draft` / `delistd send --manual`.

Se o Delistd não tiver um e-mail válido registado para um corretor, procure no
site da empresa uma página de privacidade ou de "as suas escolhas de
privacidade"; as empresas de adtech abrangidas pelas leis estaduais dos EUA têm
cada vez mais uma.

## O que esperar

- Muitos nem sequer respondem, mas continuam obrigados a agir.
- Alguns dirão que "não o reconhecem" porque se guiam por cookies ou
  identificadores de dispositivos, não pelo seu nome. Se não tiver os
  identificadores de rastreio deles (por exemplo, porque bloqueia cookies
  de terceiros), pode genuinamente não haver nada associado ao seu nome, mas o
  pedido obriga-os, ainda assim, a verificar.
- Alguns pedirão que utilize um formulário específico. Siga-o.

## Identificadores de dispositivo e de publicidade {#device-ids}

Algumas empresas de publicidade conhecem o seu telefone, televisor ou navegador principalmente por um número de identificação. Não indicam que guardem o seu nome ou endereço de e-mail, pelo que o Delistd não lhes envia e-mails. Tem de agir a partir do próprio dispositivo, por esta ordem.

1. Para obter o apagamento de dados, abra primeiro a ligação da empresa abaixo no dispositivo ou navegador em causa. O formulário lê aí o identificador ou pede-lhe que introduza o seu identificador de publicidade.
2. Depois, impeça o rastreio futuro. iPhone: Definições → Privacidade e segurança → Monitorização, desative «Permitir pedidos de monitorização de apps». Android: Definições → Privacidade → Anúncios, elimine o identificador de publicidade.
3. Numa smart TV, desative a personalização de anúncios e os dados de visualização. No navegador, bloqueie os cookies de terceiros e apague os existentes.

Se apagar primeiro o identificador ou os cookies, a empresa pode já não encontrar os dados antigos. Algumas empresas oferecem apenas a oposição, não o apagamento.

### Empresas

{{< device-id-vendors >}}
