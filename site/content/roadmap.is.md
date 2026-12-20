---
title: "Vegvísir"
description: "Hvað Delistd vinnur að næst, hvað er til skoðunar og hvað er þegar komið út. Þemu án dagsetninga."
---

Þetta er listi yfir áform án dagsetninga og ekkert í honum er loforð. Hann nær yfir það sem verkefnið ætlar að gera, og ætlar ekki að gera, næstu tólf mánuði eða svo. Það sem þegar er komið út er í [breytingaskránni](/changelog/). Hugmyndir og atkvæði eru velkomin í [Discussions](https://github.com/drumandbytes/delistd/discussions).

## Næst: útgáfa 4.0

Stór útgáfa, því báðir liðirnir hér að neðan verða hluti af [stöðugleikasamningnum](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**Listi gagnamiðlara sem gagnaútgáfa.** Í dag er listinn YAML-skrá sem sótt er af aðalgreininni. Áætlunin:

- Listi gagnamiðlara, gátlistinn til að eyða aðgöngum og listi persónuverndaryfirvalda eru gefin út sem dagsettar, útgáfumerktar og undirritaðar útgáfur. YAML er áfram heimildin sem þátttakendur breyta; CI býr til þjappaðan pakka úr henni.
- Uppfærsla verður „sæktu nýju útgáfuna“ með athugasemd um hvað breyttist og þarf ekki lengur nýja appútgáfu.
- Valfrjáls tilkynning um að nýr listi sé kominn út. Hún er sjálfgefið slökkt og spyr einu sinni. Ef kveikt er á henni sækir appið eina litla skrá í mesta lagi einu sinni á dag og [persónuverndarsíðan](/is/privacy/) mun segja frá því. Án hennar er ekkert haft samband nema þú ýtir á uppfærsluhnappinn.

**MCP-þjónninn hættir að vera tilraunakenndur.** `delistd mcp` verður stöðugur þegar próf hefur læst honum og hann hefur haldið í gegnum eina útgáfu: yfirborðspróf og flytjanleikapróf skema festa nöfn verkfæra, stika og skema, og CI-verk athugar hann með öðrum biðlara. Þangað til er hann utan samningsins.

## Ekki á döfinni

- **Hýst útgáfa.** Það er enginn notandareikningur, samstilling né fjarmæling og verkefnið fær aldrei gögnin þín. Þjónusta sem geymdi upplýsingarnar þínar myndi brjóta það, svo Delistd er áfram eitthvað sem þú keyrir sjálf(ur).
- **Allt sem hefur samband við verkefnið að fyrra bragði.** Eina valfrjálsa útleiðandi athugunin á vegvísinum er tilkynningin um listann yfir gagnamiðlara hér að ofan og hún er slökkt sjálfgefið.

## Til skoðunar

- **Hönnunarkerfi.** Skjalfest safn íhluta og tákna (tokens), stílleiðbeiningasíða sem sýnir hvern íhlut í öllum ástöndum og aðgengisathugun í CI. Viðmótið á þegar hlutina; þetta myndi skrá þá og halda þeim samræmdum.
- **Stillingar viðmóts.** Fleiri valkostir um útlit og hegðun viðmótsins. Hverjir það verða er opið; segðu okkur í Discussions.
- **Mac App Store, iPhone og iPad.** Í skoðun. Mac-forrit í einangruðu umhverfi (sandbox) utan um vefviðmótið gæti takmarkað sjálfvirkni vafra og tímasettar keyrslur. iPhone og iPad eru erfiðari: iOS leyfir ekki forriti að keyra í bakgrunni eins og Delistd fylgist með pósthólfinu þínu, svo þetta yrði annað forrit en ekki flutningur. Enn sem komið er er þetta rannsókn. Undirritaðar og notariseraðar niðurhalsskrár utan verslunarinnar koma fyrst; verslunin sjálf er áfram rannsókn.

## Nýlega gefið út

- Bréf fyrir Bretland og Hong Kong, svo hvert þeirra 19 landa sem hafa staðbundin persónuverndarlög fái bréf fyrir sín eigin lög (3.7).
- Ítrekunarbréf þegar gagnamiðlari hefur ekki svarað innan frests, þar á meðal tyrknesk KVKK-útgáfa, og valkostur um að senda aðeins nafn þitt, netfang og land.
- Svör frá öðru léni, eða frá undirléni gagnamiðlarans sjálfs, eru tengd réttri beiðni. Svör sem passa við ekkert eru birt á lista svo þú getir skráð eitt undir gagnamiðlara handvirkt, í forritinu og í gegnum MCP.
- Fleiri breskir gagnamiðlarar, þrjú yfirvöld til viðbótar (Indónesía, Taívan, Hong Kong) og kvörtunarviðvaranir, eins og tyrknesku og japönsku skilareglurnar, á þínu eigin tungumáli.
- Útlitsathugun í CI sem hleður vefinn og forritið á öllum 35 tungumálunum og fellur ef texti er skorinn af eða flæðir yfir.
- Svör sem biðja um auglýsingaauðkenni í farsíma eru merkt og þú getur svarað án þess að senda það til nokkurs annars (3.5).
- Gátlistinn til að eyða aðgöngum, með tengli á eyðingarsíðu hverrar þjónustu.
- [Gagnvirk sýnikennsla](/try/is/) með tilbúnum gögnum, á 35 tungumálum.
