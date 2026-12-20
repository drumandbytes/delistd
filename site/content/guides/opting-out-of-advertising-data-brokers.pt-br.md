---
title: "Como sair dos data brokers de publicidade"
description: "A longa cauda de brokers de publicidade e de enriquecimento de dados que compram e vendem os identificadores do seu dispositivo e os seus contatos, e por que um único e-mail bem redigido cobre a maioria deles."
---

A maioria das empresas do [diretório de brokers](/pt-br/brokers/) não são sites de
busca de pessoas; são **brokers de publicidade e de enriquecimento de
dados**: eles compram, enriquecem e revendem perfis de marketing (interesses,
intenção de compra, localização aproximada, atributos do domicílio) para
anunciantes e outras empresas de dados.

Raramente têm uma página sofisticada de "remover meus dados". Mas as mesmas
leis se aplicam, e o mesmo e-mail funciona para quase todos.

## A abordagem

Envie a cada um deles um pedido de apagamento com base no GDPR (UE/EEE) ou um
pedido de exclusão com base no CCPA (Califórnia). O Delistd faz isso em
massa: é para isso que serve o `delistd send`, ou você pode enviá-los manualmente com
`delistd draft` / `delistd send --manual`.

Se o Delistd não tiver um e-mail válido registrado para um broker, procure no
site da empresa uma página de privacidade ou de "suas escolhas de
privacidade"; as empresas de adtech sujeitas às leis estaduais dos EUA têm
cada vez mais uma.

## O que esperar

- Muitos nem respondem, mas continuam obrigados a agir.
- Alguns dirão que "não reconhecem você" porque se guiam por cookies ou
  identificadores de dispositivos, não pelo seu nome. Se você não tiver os
  identificadores de rastreamento deles (por exemplo, porque bloqueia cookies
  de terceiros), pode realmente não haver nada associado ao seu nome, mas o
  pedido os obriga, ainda assim, a verificar.
- Alguns pedirão que você use um formulário específico. Siga-o.

## Identificadores de dispositivo / publicidade

Para os brokers com a etiqueta **device-id-only**, a ação útil não é um e-mail;
é redefinir o identificador de publicidade do seu celular (iOS: Ajustes →
Privacidade e Segurança → Rastreamento / Publicidade da Apple; Android:
Configurações → Privacidade → Anúncios) e desativar a personalização de
anúncios. Essas páginas trazem os detalhes.
