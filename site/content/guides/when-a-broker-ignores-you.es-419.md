---
title: "Cuando un corredor lo ignora"
description: "Qué hacer cuando un corredor de datos ignora su solicitud: plazos, las pruebas que conviene conservar y cómo reclamar ante una autoridad de control, con lo que cabe esperar."
---

La mayoría de los corredores cumplen en cuanto llega una solicitud: la propia solicitud, y la responsabilidad que genera, hace el trabajo. Algunos no lo hacen, y estos son los pasos que puede dar entonces.

## 1. Conozca el plazo

- RGPD (UE/EEE): un mes desde el día en que el responsable recibió la solicitud.
  Prorrogable hasta dos meses más solo si se lo comunicaron, con los motivos,
  dentro del primer mes.
- RGPD del Reino Unido: lo mismo, un mes, prorrogable dos.
- CCPA (California): 45 días, prorrogables una vez hasta un total de 90 con
  aviso.
- Otras leyes estatales de EE. UU.: normalmente 45 días (algunas 30), a menudo
  con una prórroga.

Un «hemos recibido su correo» automático no es una respuesta. El plazo se
incumple cuando transcurre el periodo sin una respuesta sustancial, sin
confirmación de la supresión y sin una denegación motivada.

## 2. Conserve las pruebas

Ejecute `delistd export`. Genera un único documento por corredor: qué se envió y
cuándo, una copia de la solicitud, cada respuesta y su fecha, la fase actual del
proceso y una lista explícita de los responsables que están **fuera de plazo y
sin respuesta sustancial**. El plazo cuenta desde el primer envío posterior a la
última respuesta sustancial del corredor; los reenvíos automáticos no lo
reinician. `--format html` se imprime limpiamente a PDF para adjuntarlo a una
reclamación.

Una reclamación es más sólida si puede demostrar:

- la solicitud original (fecha, destinatario, texto completo);
- la prueba de que se entregó (que no rebotó, o una respuesta que la cita);
- cualquier acuse de recibo o respuesta parcial, con fechas;
- la fecha en que venció el plazo;
- en caso de denegación: el motivo que alegan, para poder explicar por qué no se
  sostiene.

`delistd export` reúne todo esto salvo el justificante de entrega en bruto de su
proveedor de correo; conserve también ese.

## 3. Elija la autoridad de control adecuada

Conforme al artículo 77 del RGPD, puede presentar una reclamación ante la
autoridad de protección de datos del país de la UE/EEE donde vive, donde trabaja
o donde se produjo la infracción, a su elección. La
[página de autoridades](/es-419/authorities/) las enumera todas; `delistd export`
también indica la de su país.

- Corredores transfronterizos: aun así presenta la reclamación ante su autoridad
  *local*. Si la empresa opera en varios países de la UE, esa autoridad se
  coordina con la autoridad «principal» del corredor mediante el mecanismo de
  ventanilla única; no tiene que averiguar cuál es ni reclamar en el extranjero.
- Alemania: para una reclamación contra una empresa privada, acuda a la autoridad
  de control de su propio estado federado (Land), no a la BfDI federal. El sitio
  de la BfDI enlaza la lista de las 16 autoridades estatales.
- Reino Unido: reclame ante la ICO en
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Presente la reclamación

Todas las autoridades admiten reclamaciones de forma gratuita, la mayoría
mediante un formulario en línea. Incluya:

- sus datos de identificación y contacto;
- el nombre del corredor y (si lo conoce) su dirección;
- qué pidió y cuándo, y que se basó en el artículo 17;
- lo que hicieron o no hicieron, con fechas;
- el PDF de `delistd export` y sus registros de correo como anexos;
- lo que quiere: una orden de que supriman sus datos y lo confirmen.

No necesita abogado ni haber sufrido un perjuicio concreto.

## 5. Qué esperar

- La autoridad debe informarle sobre el curso de la reclamación en un plazo de
  tres meses, y usted puede acudir a los tribunales contra ella (artículo 78) si
  guarda silencio o archiva el caso
  sin una buena razón.
- Los resultados van desde una carta al corredor (a menudo suficiente por sí
  sola), pasando por una orden vinculante de supresión, hasta una multa.
- La mayoría de las autoridades son lentas; los casos pueden tardar de uno a
  varios años. Pero una reclamación abierta es en sí misma una presión sobre la
  empresa, y muchos corredores resuelven la solicitud individual en cuanto la
  autoridad se pone en contacto.

## 6. Indemnización

El artículo 82 del RGPD reconoce el derecho a indemnización por daños y
perjuicios materiales *o* inmateriales (incluida la angustia) causados por una
infracción. Las demandas se presentan ante los tribunales civiles ordinarios de
su país, a menudo por un procedimiento de escasa cuantía. Las cantidades
concedidas por una sola solicitud de supresión ignorada son modestas, pero la
opción existe.

## 7. noyb y vías colectivas

[noyb.eu](https://noyb.eu) publica plantillas de reclamación listas para usar y a
veces asume casos estratégicos directamente. Algunos países también permiten que
organizaciones de consumidores o de privacidad ejerzan acciones de representación
conforme al artículo 80.

## 8. Estados Unidos

- California: si una empresa no responde, denúnciela ante la Agencia de
  Protección de la Privacidad de California (CPPA) o ante la fiscalía general del
  estado.
- Otros estados: las reclamaciones van a la oficina de la fiscalía general del
  estado; por lo general no existe un derecho de acción privada por incumplir una
  supresión.
- DELETE Act de California: los residentes pueden enviar una única solicitud de
  supresión a todos los corredores de datos registrados a través de la
  plataforma DROP del estado ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)).
  Los corredores deben procesar las solicitudes desde el 1 de agosto de 2026 y
  tienen 90 días para eliminar los datos tras la coincidencia. Úsela primero y
  después persiga a los corredores que lo ignoren.

---

*Nada de esto es asesoramiento jurídico. Usted es responsable de lo que presente
a cualquier autoridad.*
