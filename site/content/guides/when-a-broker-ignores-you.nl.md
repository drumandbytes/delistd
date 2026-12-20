---
title: "Als een broker u negeert"
description: "Als een databroker uw verzoek negeert: termijnen, het bewijs dat u moet bewaren en hoe u een klacht indient bij een toezichthoudende autoriteit, met wat u kunt verwachten."
---

De meeste brokers voldoen aan een verzoek zodra het binnen is: het verzoek zelf, en de aansprakelijkheid die het meebrengt, doet het werk. Sommige doen dat niet, en dit is het escalatiepad.

## 1. Ken de termijn

- AVG (EU/EER): een maand na de dag waarop de verwerkingsverantwoordelijke het verzoek ontving. Te verlengen met maximaal twee maanden, alleen als hij u dat binnen de eerste maand met redenen heeft meegedeeld.
- UK GDPR: hetzelfde, een maand, te verlengen met twee.
- CCPA (Californië): 45 dagen, eenmaal te verlengen tot in totaal 90 met kennisgeving.
- Andere Amerikaanse staatswetten: doorgaans 45 dagen (sommige 30), vaak met één verlenging.

Een geautomatiseerde "we hebben uw e-mail ontvangen" is geen reactie. De termijn is overschreden wanneer de periode verstrijkt zonder inhoudelijk antwoord, zonder bevestiging van wissing en zonder gemotiveerde weigering.

## 2. Bewaar het bewijs

Voer `delistd export` uit. Dat levert per broker één document op: wat er is verstuurd en wanneer, een kopie van het verzoek, elke reactie met datum, de huidige fase in de pipeline en een expliciete lijst van de verwerkingsverantwoordelijken die **de termijn hebben overschreden zonder inhoudelijke reactie**. De termijn loopt vanaf de eerste verzending na de laatste inhoudelijke reactie van de broker; automatische herverzendingen laten de termijn niet opnieuw ingaan. `--format html` print netjes naar pdf, om bij een klacht te voegen.

Een klacht staat sterker als u kunt aantonen:

- het oorspronkelijke verzoek (datum, ontvanger, volledige tekst);
- bewijs dat het is afgeleverd (geen bounce, of een reactie die het citeert);
- elke ontvangstbevestiging of gedeeltelijke reactie, met data;
- de datum waarop de termijn verliep;
- bij een weigering: hun opgegeven reden, zodat u kunt uitleggen waarom die niet standhoudt.

`delistd export` verzamelt dit alles, behalve het ruwe afleverbewijs van uw e-mailprovider; bewaar dat ook.

## 3. Kies de juiste toezichthoudende autoriteit

Op grond van artikel 77 AVG kunt u een klacht indienen bij de gegevensbeschermingsautoriteit van het EU/EER-land waar u woont, waar u werkt of waar de inbreuk plaatsvond, naar keuze. De [pagina met toezichthouders](/nl/authorities/) vermeldt ze allemaal; `delistd export` noemt ook die van uw land.

- Grensoverschrijdende brokers: u dient de klacht toch in bij uw *eigen* autoriteit. Bij een bedrijf dat in meerdere EU-landen actief is, stemt die autoriteit af met de "leidende" autoriteit van de broker volgens het één-loketmechanisme; u hoeft niet uit te zoeken welke dat is of in het buitenland te klagen.
- Duitsland: voor een klacht tegen een particulier bedrijf gaat u naar de toezichthouder van uw eigen deelstaat (Land), niet naar de federale BfDI. De site van de BfDI verwijst naar de lijst van de 16 deelstaatautoriteiten.
- VK: dien uw klacht in bij de ICO via [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Dien de klacht in

Elke autoriteit behandelt klachten gratis, de meeste via een online formulier. Vermeld:

- uw identificatie- en contactgegevens;
- de naam en (indien bekend) het adres van de broker;
- wat u hebt gevraagd en wanneer, en dat u zich op artikel 17 beriep;
- wat ze wel of niet hebben gedaan, met data;
- de pdf van `delistd export` en uw e-mailgegevens als bijlagen;
- wat u wilt: een bevel om uw gegevens te wissen en dat te bevestigen.

U hebt geen advocaat nodig en u hoeft geen specifieke schade te hebben geleden.

## 5. Wat u kunt verwachten

- De autoriteit moet u binnen drie maanden over de voortgang informeren, en u kunt naar de rechter stappen (artikel 78) als ze niets laat horen of de zaak zonder goede reden afwijst.
- De uitkomsten variëren van een brief aan de broker (vaak al voldoende), via een bindend bevel tot wissing, tot een boete.
- De meeste autoriteiten zijn traag; zaken kunnen een tot enkele jaren duren. Maar een lopende klacht zet het bedrijf zelf onder druk, en veel brokers handelen het individuele verzoek af zodra de autoriteit contact opneemt.

## 6. Schadevergoeding

Artikel 82 AVG geeft recht op schadevergoeding voor materiële *of* immateriële schade (waaronder leed) veroorzaakt door een inbreuk. Vorderingen lopen via de gewone burgerlijke rechter van uw land, vaak via een eenvoudige procedure voor kleine vorderingen. De bedragen die voor één genegeerd wissingsverzoek worden toegekend zijn bescheiden, maar de mogelijkheid bestaat.

## 7. noyb en collectieve routes

[noyb.eu](https://noyb.eu) publiceert kant-en-klare klachtsjablonen en neemt soms rechtstreeks strategische zaken aan. In sommige landen mogen ook consumenten- of privacyorganisaties collectieve acties instellen op grond van artikel 80.

## 8. Verenigde Staten

- Californië: meld een niet-reagerend bedrijf bij de California Privacy Protection Agency (CPPA) of de Attorney General van de staat.
- Andere staten: klachten gaan naar het kantoor van de Attorney General van de staat; als een bedrijf uw gegevens niet verwijdert, kunt u doorgaans niet zelf naar de rechter stappen (er is geen "private right of action").
- Californische DELETE Act: inwoners kunnen via het DROP-platform van de staat één verwijderverzoek sturen naar elke geregistreerde databroker ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)). Brokers moeten verzoeken sinds 1 augustus 2026 verwerken en hebben na het koppelen 45 dagen om te verwijderen. Gebruik dit eerst en ga daarna achter individuele brokers aan die u negeren.

---

*Niets hiervan is juridisch advies. U bent zelf verantwoordelijk voor wat u bij een autoriteit indient.*
