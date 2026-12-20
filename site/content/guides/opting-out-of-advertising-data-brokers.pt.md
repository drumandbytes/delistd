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

## Identificadores de dispositivo / publicidade

Para os corretores com a etiqueta **device-id-only**, a ação útil não é um e-mail;
é repor o identificador de publicidade do seu telemóvel (iOS: Definições →
Privacidade e segurança → Seguimento / Publicidade da Apple; Android: Definições →
Privacidade → Anúncios) e desativar a personalização de anúncios. Essas páginas
têm os pormenores.
