# Changelog

## [3.11.0](https://github.com/drumandbytes/delistd/compare/v3.10.5...v3.11.0) (2026-12-31)


### Features

* **authorities:** add Indonesia, Taiwan and Hong Kong ([166367c](https://github.com/drumandbytes/delistd/commit/166367c626f373b2c098cd0c1b67a8b6341782b4))
* **auto:** split shared send budget across profiles ([494f055](https://github.com/drumandbytes/delistd/commit/494f0554b58d113f74b05bd6f8b8553a7dffeca8))
* **brokers:** add 12 UK B2B, people-search and credit data brokers ([e80564d](https://github.com/drumandbytes/delistd/commit/e80564df06adf69d43a2829cb3b579291007bdf5))
* **brokers:** add 12 UK consumer data and lead-generation brokers ([ff9859e](https://github.com/drumandbytes/delistd/commit/ff9859e7a16d021041223de8d06a473298dc0b61))
* **brokers:** add 22 UK data brokers to the verified list ([83ffbb2](https://github.com/drumandbytes/delistd/commit/83ffbb2d512bec069f525fc3a896617c11d403ba))
* **brokers:** add an optional search_url field with validation and a link builder ([aa5c167](https://github.com/drumandbytes/delistd/commit/aa5c16778097a932a2716810a0b6b8305dcb9a14))
* **brokers:** add email_countries and email Spokeo only from EU and EEA profiles ([c84c928](https://github.com/drumandbytes/delistd/commit/c84c9286942a3382cb1c81da59cecdc364675ed2))
* **brokers:** add euro-pro, demda, besurance-his and akv-europa ([983cc74](https://github.com/drumandbytes/delistd/commit/983cc7431d5b0997ca1455c5c0c61ac38e5c0969))
* **brokers:** add recruitbot ([1b188f4](https://github.com/drumandbytes/delistd/commit/1b188f44ce7d01f13f643774770a38809f0eb3e9))
* **brokers:** add the ai-provider category and verified AI company entries ([8cd90b1](https://github.com/drumandbytes/delistd/commit/8cd90b125f3eb01e7103ddf4c00b1dce82444872))
* **brokers:** add the verified Whitepages search link ([39c4e31](https://github.com/drumandbytes/delistd/commit/39c4e3199ad2ee19828632cfc608a77ac7f78cbd))
* **brokers:** add xAI, Midjourney and Perplexity, and update Meta AI contacts ([87c420f](https://github.com/drumandbytes/delistd/commit/87c420fa6dea5ff31b8845fc089af8893a934ba1))
* **brokers:** add-broker takes flags for the six fields the web form has ([ce13ee5](https://github.com/drumandbytes/delistd/commit/ce13ee5ff91c2a1b3ad7ef4b80f64c682b3c7eac))
* **cli:** add delistd listed to open search links and record still-listed checks ([e81c666](https://github.com/drumandbytes/delistd/commit/e81c666682c1bb237979f92451acb0c6dc8a9b34))
* **cli:** group broker and bounce commands, fold status into pipeline ([909b7e5](https://github.com/drumandbytes/delistd/commit/909b7e5cd7646abcd025c3aec773b23cb9941551))
* **cli:** review replies, settle tasks and forms, delete history and send a test email from the CLI ([62b9c82](https://github.com/drumandbytes/delistd/commit/62b9c82b10152e481333fc3223cb9798a3b35f3b))
* **complaint:** warn that a KVKK complaint is only taken between day 31 and day 60 ([b6d864b](https://github.com/drumandbytes/delistd/commit/b6d864b1c9a5c8d4a15c4c0f2035d07f66085c22))
* **complaint:** warn that the Japanese PPC takes complaints by phone only ([af28417](https://github.com/drumandbytes/delistd/commit/af284171ce5b6f1446bc861e5ccdb3f4d69c646e))
* **config:** add a key registry and the config list|get|set command ([c835dd1](https://github.com/drumandbytes/delistd/commit/c835dd13fce76c555cfd8697cbc5e976fea83151))
* **config:** add options.english_copy to choose which translated letters carry an English copy ([c937db4](https://github.com/drumandbytes/delistd/commit/c937db4d333a1b78b7f5bf0fce5bb6ba1333bb3c))
* **config:** config add|rm for list settings and config secret for mail passwords ([6d0afa3](https://github.com/drumandbytes/delistd/commit/6d0afa323b399b67db378943552284d16c5fd61f))
* **config:** make AI providers opt-in with options.ai_providers ([4e74b76](https://github.com/drumandbytes/delistd/commit/4e74b764e9585821f9ef7d9a56fb41241d4efea7))
* **config:** make options.english_copy opt-in ([1ed0adb](https://github.com/drumandbytes/delistd/commit/1ed0adbe587caeb92ba79b9d50ac22f8767b3f9d))
* **config:** per-profile advertising IDs, kept out of requests and exports ([d35f1dd](https://github.com/drumandbytes/delistd/commit/d35f1dd5b47fe25b61da57dfa76f10e0ba1d0e9a))
* **config:** profile edit takes flags for date of birth and the other-names, emails, addresses and phones ([12d56a3](https://github.com/drumandbytes/delistd/commit/12d56a319818e9a2cf69d2fd2ff17ee2d2e8d8d0))
* **config:** warn when a setup relies on something Delistd 4.0 removes ([d636860](https://github.com/drumandbytes/delistd/commit/d636860f08b7a95a9f784346d4ea2c955b05cbd1))
* **history:** record still-listed checks and shorten the resend wait after a listed one ([a57b525](https://github.com/drumandbytes/delistd/commit/a57b525f2516324df8ca29cd888257450d4f7881))
* **history:** record whether each request was sent with minimal details ([fe793fb](https://github.com/drumandbytes/delistd/commit/fe793fb8f42a8bfb42e36701dda1bb235371154e))
* **i18n:** add the complaint warning translations to all 34 catalogs ([b834d63](https://github.com/drumandbytes/delistd/commit/b834d6306fff8cf93bc63cb9423b14261aece30d))
* **i18n:** add the Nationality label to every catalog and refresh the page snapshot ([b2e39e3](https://github.com/drumandbytes/delistd/commit/b2e39e35cf4359cc508ef3ca97e99e4b8a01e977))
* **i18n:** translate the new Settings strings into all 34 languages ([394244c](https://github.com/drumandbytes/delistd/commit/394244c9bd6f17a19e3515ef7cfcb0543c1f9055))
* **i18n:** translate the reply-type placeholder into every catalog ([71d3740](https://github.com/drumandbytes/delistd/commit/71d374072d0b56df54a29d845bfb40f88a3a0bad))
* **i18n:** translate the set-reply-type strings into every catalog ([245cdbd](https://github.com/drumandbytes/delistd/commit/245cdbd789283b04e28cdb1b5a82a5cf04260410))
* **inbox:** attribute replies from another domain through the Message-ID they quote ([3d7b997](https://github.com/drumandbytes/delistd/commit/3d7b997dc0c7eb5e794a79573275c4ff63d74e68)), refs [#448](https://github.com/drumandbytes/delistd/issues/448)
* **inbox:** flag replies that ask for an advertising ID ([1c37b67](https://github.com/drumandbytes/delistd/commit/1c37b673677297ab33c1b947e4b7e45e7a306238))
* **inbox:** list unmatched replies and attach one to a broker by hand ([f1d619d](https://github.com/drumandbytes/delistd/commit/f1d619ddcf3362ae86313f3e6ef776bf016e29e7)), refs [#448](https://github.com/drumandbytes/delistd/issues/448)
* **inbox:** match replies from a subdomain of a broker's own domain ([23ebb09](https://github.com/drumandbytes/delistd/commit/23ebb09af158b00106e1ad4701dfe8e8e811aef9)), refs [#448](https://github.com/drumandbytes/delistd/issues/448)
* **letters:** add a Turkish KVKK follow-up letter for a broker that never replies ([6ee680e](https://github.com/drumandbytes/delistd/commit/6ee680e57a0451d83e97710a777a4bc0afa680d4))
* **letters:** add a UK GDPR letter for GB profiles and sharpen the GDPR wording ([2020bbe](https://github.com/drumandbytes/delistd/commit/2020bbe781fd7a60410480b551fcede885844270))
* **letters:** add an English GDPR letter for AI providers ([78c5aac](https://github.com/drumandbytes/delistd/commit/78c5aac88124b0f120bbe0b35bedafa4fec49391))
* **letters:** add Australian letters based on section 36(1) of the Privacy Act 1988 ([4b21952](https://github.com/drumandbytes/delistd/commit/4b219528ca0df9fd3f050afe479dea395e370c57))
* **letters:** add options.minimal_details to send only name, email and country ([6d57a47](https://github.com/drumandbytes/delistd/commit/6d57a473d25d746a9706290b713fdfe1317678d1))
* **letters:** add the Hong Kong PDPO letter (direct-marketing opt-out and access request) ([6e1491b](https://github.com/drumandbytes/delistd/commit/6e1491b2d703bf0f5e5410755e5792f20ef3cf7d))
* **letters:** print the nationality in the KVKK letter and follow-up when set ([931b139](https://github.com/drumandbytes/delistd/commit/931b139469faa1fdad7851d11cc34539b0a3ef75))
* **letters:** print the Telefon line in the Malay complaint ([e36b29e](https://github.com/drumandbytes/delistd/commit/e36b29ea148f6ecb7cc40c98a4a00f08fe98a142))
* **letters:** send a follow-up letter when a broker never replies past the deadline ([dfa1917](https://github.com/drumandbytes/delistd/commit/dfa19173a22371091ff99f8861d43ef11ecc2246))
* **mcp:** declare action, outcome and profile_field as enums in the input schemas ([c7e9c7b](https://github.com/drumandbytes/delistd/commit/c7e9c7ba65aadeb36b423c105ad472501b82c185))
* **mcp:** declare output schemas and pin the tool surface with a golden test ([94a588f](https://github.com/drumandbytes/delistd/commit/94a588fceba82c278505cb0805a67c1a2aa8fe96))
* **mcp:** express exactly-one-of and the batch size limits in the input schemas ([4e022c0](https://github.com/drumandbytes/delistd/commit/4e022c0328eb46a0eca44d30820b79c2be8e1bba))
* **mcp:** thread-match in scan_inbox and add a read-only list_unmatched_replies tool ([9ad2b26](https://github.com/drumandbytes/delistd/commit/9ad2b269b652d44eabeaa863ade394fa6d39167a)), refs [#448](https://github.com/drumandbytes/delistd/issues/448)
* **profile:** a flag for every field, and for the profile's own mail account ([5fbbd32](https://github.com/drumandbytes/delistd/commit/5fbbd32ae15af5f4b07640ddf9df518ed7bd2bf1))
* **profile:** add an optional national_id field printed in the KVKK letter ([467a856](https://github.com/drumandbytes/delistd/commit/467a8566f4dc017cec723f4af6f39cffdb4d465e))
* **profile:** add an optional nationality field, set by flag, config key and web form ([c25449c](https://github.com/drumandbytes/delistd/commit/c25449ce6ee2bd22c71f96dc36c9ef26bef24289))
* **schedule:** the time between automatic cycles is a setting, in the CLI and the Automation card ([a0fcbf4](https://github.com/drumandbytes/delistd/commit/a0fcbf4c548195760ee03d0bfb44d04b6e41df1b))
* **send:** make the resend wait follow the reply stage ([c37f9a1](https://github.com/drumandbytes/delistd/commit/c37f9a15d6f5139c622b45cba2e40b0a9df7345e))
* **site:** add iPhone and iPad to the roadmap exploration and translate it into all 35 languages ([adc804a](https://github.com/drumandbytes/delistd/commit/adc804a6b4a8e2cf6869f47c746dd020b938986c))
* **site:** changelog page, what leaves your machine on the privacy page, release attestations ([d44209e](https://github.com/drumandbytes/delistd/commit/d44209e10396a3fc06c133241e0df6b83b8d284f))
* **site:** filter the opt-out guides list by the same region as the directory ([8992197](https://github.com/drumandbytes/delistd/commit/8992197b7fd2ab8a6261d0d489fdd6092a5a3a09))
* **site:** fold unresearched credit-bureau and background-check guides into two shared pages ([0f0de1d](https://github.com/drumandbytes/delistd/commit/0f0de1dbd8a33bb25c7fecfeac0a7bbc6b169aef))
* **site:** interactive web UI demo at /try, built from a fictional account ([b0c5c02](https://github.com/drumandbytes/delistd/commit/b0c5c02c16fc55234ceea9845fc1c1273c4d7217))
* **site:** offer pan-EU and global guides in the 11 non-EU languages, render every language from one template ([660e24c](https://github.com/drumandbytes/delistd/commit/660e24c7ed27d7a00dffa6701fa277049b0d5d10))
* **site:** one guide for device-ID vendors instead of a page each ([0658494](https://github.com/drumandbytes/delistd/commit/06584949877be72235a0c08e80b6f50f2fa014f5))
* **site:** one-row nav with a More menu, a link-list language picker, and the broker sheet on translated home pages ([186901f](https://github.com/drumandbytes/delistd/commit/186901f87ffae1e2c3ef07361f54df31a79e5f7d))
* **site:** open the broker directory on EU and global brokers from EU-language pages ([c205b2d](https://github.com/drumandbytes/delistd/commit/c205b2daff2c2e0d22af212b581266f0ac1a3d72))
* **site:** roadmap page, linked from the footer ([dd0904c](https://github.com/drumandbytes/delistd/commit/dd0904c30c6e44c8ae026576cf484452f1b22006))
* **site:** translate broker category labels in the directory table and filter ([0d82a64](https://github.com/drumandbytes/delistd/commit/0d82a6458ae6e6fdbb365be958f7e8ec8e471b10))
* **site:** translate the /try tour, link the demo from the nav, polish its styling ([d589941](https://github.com/drumandbytes/delistd/commit/d589941fee3679bbd425d0ca18a1834d33f225f9))
* **site:** translate the broker directory page into all 34 languages ([a236933](https://github.com/drumandbytes/delistd/commit/a23693328f3d03a0f23a17594bc337cc802b14d2))
* **site:** translate the home page title into every language ([6f6c257](https://github.com/drumandbytes/delistd/commit/6f6c257a7a1d1f64292b34b5174e8fcccee4c810))
* **site:** translate the opt-out guides for the languages each broker applies to ([3d8bd0d](https://github.com/drumandbytes/delistd/commit/3d8bd0d7c48a1b25d22e1aa66d0dd12b808466ba))
* **site:** warn on every translated guide that it is AI-drafted and not legal advice ([2af2eae](https://github.com/drumandbytes/delistd/commit/2af2eae0e12b95d7acdc0797b22b3c37c45d59a1))
* start new EEA and UK setups with European and worldwide brokers ([4843f80](https://github.com/drumandbytes/delistd/commit/4843f80aa5cf26a4d14295074fa342bb8e44d1b7))
* **template:** add Colorado Privacy Act (CPA) template and regulator support ([95ddb80](https://github.com/drumandbytes/delistd/commit/95ddb80fc8d71042a3620d917220551671c3b15d))
* **template:** append the English letter to translated removal, follow-up and complaint letters ([df6d433](https://github.com/drumandbytes/delistd/commit/df6d43379cb16e8b6e58ce7fc28313a6eff6d9e7))
* **web:** add a Settings checkbox and config key for options.followup ([74874e2](https://github.com/drumandbytes/delistd/commit/74874e2119a9bc22d3fef9a5d4dabcc459ffd84a))
* **web:** add the English copy checkboxes to Settings, with translations ([53da692](https://github.com/drumandbytes/delistd/commit/53da692b417d77034993a4e2e3bb1c567f85a7e0))
* **web:** answer a broker that asks for an advertising ID ([813fac1](https://github.com/drumandbytes/delistd/commit/813fac186fb96a44cf562a1603df2189ad7ad97c))
* **web:** ask for a scope before a profile's first send, and say what sending does ([43a9205](https://github.com/drumandbytes/delistd/commit/43a920541b1f6fe931379ae3f143305874297883))
* **web:** bulk mark-sent, send preview, ignore daily limit, other-country brokers and drafts that follow the filter ([1b1a814](https://github.com/drumandbytes/delistd/commit/1b1a814b7cc1a033e1ca74fc6586a80eebbebe32))
* **web:** check if still listed from the Brokers page, with a listed-again badge and dashboard counts ([e209f88](https://github.com/drumandbytes/delistd/commit/e209f884d0b8a435e1f2280813808bd8d3fc493d))
* **web:** check/force broker updates, country picker and sources on the accounts page ([e83649f](https://github.com/drumandbytes/delistd/commit/e83649f12e8381404f95e8320ff574184ff62072))
* **web:** edit dry run, broker file, excluded brokers, browser and TLS settings ([9473fe8](https://github.com/drumandbytes/delistd/commit/9473fe8f29b2105a5cb81cbb749cd0e13bc16d45))
* **web:** edit the inbox folder and archive settings in Settings ([cad3168](https://github.com/drumandbytes/delistd/commit/cad3168b2910080822f35aad6817f45855fd5548))
* **web:** export date filter and complaint language and broker pick on the History page ([a7fb2b5](https://github.com/drumandbytes/delistd/commit/a7fb2b5a35401bcf0d711dd0ad331292aa1bdf3f))
* **web:** list unmatched replies on the Pipeline page and file one under a broker ([f379aa8](https://github.com/drumandbytes/delistd/commit/f379aa848a7e268621df8fd1cd59e581fe2e1420))
* **web:** look-back days, per-item unverified bounce confirm and a note on mark-bounced ([027ee5b](https://github.com/drumandbytes/delistd/commit/027ee5b4d677b7d5d3e217819ee606a185325b12))
* **web:** name the United Kingdom in the local-law settings and banner text ([6314d3b](https://github.com/drumandbytes/delistd/commit/6314d3b120df4a7fc459facf29338bb36e05d45c))
* **web:** note broker counts for non-US profiles under Target Regions and in list-brokers ([1a24454](https://github.com/drumandbytes/delistd/commit/1a24454016009726e3280aa3d9277c7806ae5b66))
* **web:** offer the verified list as a smaller first send ([3c3f664](https://github.com/drumandbytes/delistd/commit/3c3f664c5717191e08fa6b3dcf556a0052d468b3))
* **web:** open confirmation links from the UI, and translate the new parity strings into all 34 languages ([dcc7f2c](https://github.com/drumandbytes/delistd/commit/dcc7f2c18b110edb8e00b7c1834d1cbad72987cf))
* **web:** plain-words scope choice and a shorter first-send card ([01bddeb](https://github.com/drumandbytes/delistd/commit/01bddeb482c4b0bea578891167559c4e02d45053))
* **web:** point California residents to DROP in the template setting and document it ([9af7506](https://github.com/drumandbytes/delistd/commit/9af75065e530374249c02498a140ce2dee4b24d9))
* **web:** say that a no-data reply is normal and needs nothing ([a5198c9](https://github.com/drumandbytes/delistd/commit/a5198c99f18a41cc35c88866fc19cb96f11f5fbe))
* **web:** set a reply's type by hand from the review page ([#392](https://github.com/drumandbytes/delistd/issues/392)) ([4f9a532](https://github.com/drumandbytes/delistd/commit/4f9a532b74a9d96051da5798f0abed2ce05e7c25))
* **web:** translate the complaint zip warnings with the request language ([d95df81](https://github.com/drumandbytes/delistd/commit/d95df81d48ad5d839b221ab32ed9fbf61f013578))


### Bug Fixes

* **accountmail:** hold the cooldown across failed retries and serialize sends ([2f8b19f](https://github.com/drumandbytes/delistd/commit/2f8b19fac4935af0c3e94c58dfe5c37fa22569dc))
* **audit:** make two tests independent of fsync speed and the local time zone ([085304b](https://github.com/drumandbytes/delistd/commit/085304b356e356137d07c0dc95dbb5268ff335f8))
* **audit:** merge eight duplicate mailboxes (first-id-bidder, thunder HK, loopme, monocl-ab, equifax-marketing, tsg-holdco, customer-asset, la-poste-mediapost) ([1997e6b](https://github.com/drumandbytes/delistd/commit/1997e6b623ac0cd59aa9a3f52e13d43924d1bdb3))
* **audit:** remove three entries with no channel and a dead site, fix two stale URLs ([d33f289](https://github.com/drumandbytes/delistd/commit/d33f2890a6dc30d95258d5279fe069038df88a35))
* **audit:** second pre-ship pass over the new code ([a79ec2f](https://github.com/drumandbytes/delistd/commit/a79ec2ff7b725fcc75835169b14fc28c9e2419ed))
* **audit:** stop opening IAB review PRs that have nothing to review ([3e02aeb](https://github.com/drumandbytes/delistd/commit/3e02aeb2c27b9ddbb35941ad07a5ac1013c8ff3f))
* **audit:** whole-codebase pre-ship pass ([bbb229f](https://github.com/drumandbytes/delistd/commit/bbb229f2c43d440c30ba25721a189a35138d0ff1))
* **authorities:** add the PCPD complaint address and email and name form OPS003 in the Hong Kong letter ([4a51faa](https://github.com/drumandbytes/delistd/commit/4a51faab083dc7993a5df859ce4aa4208a3aa6e0))
* **authorities:** correct the Indonesia, Taiwan and Hong Kong notes ([2797c4b](https://github.com/drumandbytes/delistd/commit/2797c4bf22573fe54bd6d846bd70aafd5c8cd387))
* **authorities:** drop the unconfirmed article numbers from the Indonesia identity note ([2de1fc1](https://github.com/drumandbytes/delistd/commit/2de1fc1bc18263bb9b767673d46562bc02ceb6ff))
* **brokers:** add the TransUnion UK marketing route and its verified DPO address ([547a12a](https://github.com/drumandbytes/delistd/commit/547a12acbf9f5999ca47983a856ff405648daaa0))
* **brokers:** align UK broker notes with what each policy says ([29b20de](https://github.com/drumandbytes/delistd/commit/29b20deb75b571c1ed0034d120f8c350e00e6313))
* **brokers:** apply email_countries to list-brokers, ID replies and the evidence report ([9cb1fe3](https://github.com/drumandbytes/delistd/commit/9cb1fe31df2fbb0e5039d94901f86ff07a8345e4))
* **brokers:** clarify driven-marketing-services email spellings and DPO ([cab6ee2](https://github.com/drumandbytes/delistd/commit/cab6ee2439df397ffc5e5ef2a3e85b498ac94262))
* **brokers:** clarify the Snov.io GDPR and CCPA contact routes ([5e8920d](https://github.com/drumandbytes/delistd/commit/5e8920d171b2b5219ce9812505518968e13cbb69))
* **brokers:** confirm People Data Labs EU/UK scope from policy section 13 ([cec7b78](https://github.com/drumandbytes/delistd/commit/cec7b78edc8583325588df476659ecf3ed11a467))
* **brokers:** correct Data Locator, UKPhonebook, MyOffers and CACI notes after recheck ([0ce5f42](https://github.com/drumandbytes/delistd/commit/0ce5f42783c51fc410442cdbbb8693da2e59751a))
* **brokers:** distinguish EproDirect GDPR contacts from its California form ([d502afb](https://github.com/drumandbytes/delistd/commit/d502afb46f0996c4560c932737debcde8f1ba508))
* **brokers:** document the European request route for Marinus Analytics ([e96fb02](https://github.com/drumandbytes/delistd/commit/e96fb024a05e1aa6a15faed0be9cf51bdf266012))
* **brokers:** keep emailing Spokeo, which takes EU requests by email ([6db9f5d](https://github.com/drumandbytes/delistd/commit/6db9f5d3bbedbb5190c973f4829a1bd847535cbd))
* **brokers:** leave device-id-only brokers out of default lists ([75e96a8](https://github.com/drumandbytes/delistd/commit/75e96a89929265f8647e78040864e5292782eb9c))
* **brokers:** link both Choreograph preference portals from the global entry ([5bfbe8b](https://github.com/drumandbytes/delistd/commit/5bfbe8b822a75690e14a4bec8da57ef2475903df))
* **brokers:** make Clearview form-only and correct the PimEyes opt-out URL ([55b1f71](https://github.com/drumandbytes/delistd/commit/55b1f7176fb46feea2d68b0ab634391c03ff539f))
* **brokers:** mark 13 B2B contact databases global, not us or eu ([ae29598](https://github.com/drumandbytes/delistd/commit/ae29598b984514bf25740f052a851cb51f68f1f5))
* **brokers:** mark 82 US brokers global where their policy gives EU or UK people data rights ([2d1eef3](https://github.com/drumandbytes/delistd/commit/2d1eef33e177018f7f722470f3dda15243130497))
* **brokers:** mark Thunder Monetization as global and correct its note ([2954308](https://github.com/drumandbytes/delistd/commit/29543086acf66017eec155b0738dfefb56362dbe))
* **brokers:** note that the Clodura.AI web form needs a recheck ([edc1822](https://github.com/drumandbytes/delistd/commit/edc1822843654ad245f6db8bc90db3c3aa102fb1)), refs [#598](https://github.com/drumandbytes/delistd/issues/598)
* **brokers:** orange-click-media-commerce-ltd holds device IDs only ([6822956](https://github.com/drumandbytes/delistd/commit/682295680db024f46d19661b3cafea1cf77eeb3d))
* **brokers:** point Prospeo to its live opt-out form ([84d5387](https://github.com/drumandbytes/delistd/commit/84d538786efbc7915b9e603393c35a42429ff9e2))
* **brokers:** recheck the last 12 IAB vendors with a may-match-nothing note ([f652f54](https://github.com/drumandbytes/delistd/commit/f652f54310f95605996443bd9c2b104ee3b58d1d))
* **brokers:** recheck the other 46 IAB vendors we email ([4f2d8a8](https://github.com/drumandbytes/delistd/commit/4f2d8a887d647917d70a3ee77fd1e4cb0be05288))
* **brokers:** recheck the verified list and sync it with the main list ([abf04eb](https://github.com/drumandbytes/delistd/commit/abf04eb28fb8e0e0963b45c2c95a2d8aecfda976))
* **brokers:** record the MyOffers policy as re-read and confirmed ([adc65fc](https://github.com/drumandbytes/delistd/commit/adc65fc657e5cf73a9cb0a7f1d2b53d9ff129312))
* **brokers:** refresh UK broker contacts from their privacy pages ([ab31a82](https://github.com/drumandbytes/delistd/commit/ab31a82a27ccf1dbcf3f1b8a943b63d6b5c4f508))
* **brokers:** remove B2B-Datenbank.de at the company's request ([b347c98](https://github.com/drumandbytes/delistd/commit/b347c98cb95060864d010b26d17cb133278d670a))
* **brokers:** remove Happydemics and stop emailing 24 ad vendors that hold no names or emails ([4ce1321](https://github.com/drumandbytes/delistd/commit/4ce13212a3237d005dd05f4386ddca1e73706266))
* **brokers:** remove Hexasoft Development Sdn. Bhd. (IP2Location), not a data broker ([06fc160](https://github.com/drumandbytes/delistd/commit/06fc16062f4e7db977c104349b605fa12ac14c06))
* **brokers:** remove North American Direct Marketing at its request ([8df2fd3](https://github.com/drumandbytes/delistd/commit/8df2fd3c92f8aca1b936cac8bf6b04f3e0dda99c))
* **brokers:** replace the retired PMDSC mailbox in both lists ([dfbe303](https://github.com/drumandbytes/delistd/commit/dfbe303d8ad1ea4c9657f89ba06333670b461183))
* **brokers:** restore the US region for VIZIO using its own privacy policy ([e5d6963](https://github.com/drumandbytes/delistd/commit/e5d69637c603ccf70e9572aa70f3f28a5cd09182))
* **brokers:** reword prospecting-for-gold UK scope to what its pages say ([d0eb613](https://github.com/drumandbytes/delistd/commit/d0eb613ca69a35715162e96ee67e045670847e6c))
* **brokers:** say what a request can achieve at UK credit, fraud and ID bureaus ([eeb62fb](https://github.com/drumandbytes/delistd/commit/eeb62fbb041b53da6d9a72dcc9c484496d3722fb))
* **brokers:** scope 1st-locate-uk to GB and spell out its removal routes ([52178b9](https://github.com/drumandbytes/delistd/commit/52178b97a27df4a9ced43dd17fd96379843ea9e1))
* **brokers:** scope crediva to GB and quote its refusal notice ([d8351ec](https://github.com/drumandbytes/delistd/commit/d8351ecbd1518df97f9ebe206df65d123bbf15aa))
* **brokers:** scope eight more brokers to the US ([88d6c67](https://github.com/drumandbytes/delistd/commit/88d6c672988d26c1482c141fed22376b7dd908c2))
* **brokers:** scope Equifax marketing to the UK entity and record its objection route ([7474523](https://github.com/drumandbytes/delistd/commit/74745234228b3c07cb882d0f7c455e635b39077e))
* **brokers:** scope ten brokers that state they hold US or US and Canada data only ([ea03d26](https://github.com/drumandbytes/delistd/commit/ea03d264d3b0f4025b96452c093ed90477998a46))
* **brokers:** scope UK-only list sellers to GB ([a4c2523](https://github.com/drumandbytes/delistd/commit/a4c2523c55c6b57fdbe67a3814ce10b6db0fff3d))
* **brokers:** send B2B-Datenbank.de requests to its data protection address, DE/AT/CH only ([a0b270c](https://github.com/drumandbytes/delistd/commit/a0b270c866b1e55240c7c5b17dca8377db7a1a0c))
* **brokers:** send Ekata requests to the address its current notice names ([eb066f8](https://github.com/drumandbytes/delistd/commit/eb066f8857ae56d38f2fa528d9c5c12ba65deff4))
* **brokers:** soften electric-marketing and marketscan notes to what the pages say ([1bd5223](https://github.com/drumandbytes/delistd/commit/1bd5223084528c37339e57936453337c8393cd56))
* **brokers:** source 118-data-resource address to the ICO entry ([7bf1f34](https://github.com/drumandbytes/delistd/commit/7bf1f341f0dbb3470b511c710849958534efbdb1))
* **brokers:** stop emailing 13 vendors that hold only device or pseudonymous data ([287112d](https://github.com/drumandbytes/delistd/commit/287112d3d25ceb50126329bc21f6f832de469921))
* **brokers:** stop emailing 16 more vendors whose policy says they hold no name or email ([53a4240](https://github.com/drumandbytes/delistd/commit/53a4240e93a58bdf053431ea7af8d16247d744c9))
* **brokers:** stop emailing 23 form-only brokers and correct 64 request addresses ([da58b35](https://github.com/drumandbytes/delistd/commit/da58b3560af92fdd306256e51de7e3aacb0be272))
* **brokers:** stop emailing 53 more IAB vendors that name no profiled people's contact details ([1ed6cdd](https://github.com/drumandbytes/delistd/commit/1ed6cdd2819436a115beea96fc07bb535633d60f))
* **brokers:** stop emailing 8pod, which profiles by cookie ID only ([f558e2c](https://github.com/drumandbytes/delistd/commit/f558e2c2c96e350d8ca44a85cdea0351ade30342))
* **brokers:** stop emailing ad vendors that hold only hashed or device data ([9e6289f](https://github.com/drumandbytes/delistd/commit/9e6289fa605ada3fe8fadc3c56eda82a0f2d9d73))
* **brokers:** stop emailing Cadent, which deletes only by device ([22c2282](https://github.com/drumandbytes/delistd/commit/22c228298d50d26fd0207b2549708e473eb9d4de))
* **brokers:** stop emailing companies that take requests only by form or phone ([6cebbf9](https://github.com/drumandbytes/delistd/commit/6cebbf9f4d52b72a59c331660b1ffb5861cf34e2))
* **brokers:** stop emailing IAB vendors that cannot match a name or email ([9330efd](https://github.com/drumandbytes/delistd/commit/9330efd81c0bec5272a4162389149920526ddbe6))
* **brokers:** stop emailing Sonobi, whose privacy mailbox is inactive ([d1b25a2](https://github.com/drumandbytes/delistd/commit/d1b25a25e0b2db525734d52804b5b0b7d062fc5c)), refs [#592](https://github.com/drumandbytes/delistd/issues/592)
* **brokers:** stop the GVL importer defaulting to global and mailing device-only vendors ([b6729b1](https://github.com/drumandbytes/delistd/commit/b6729b1a245eb17b49b868f7ebebbf496934793b))
* **brokers:** tag Lead411 global, separate verified claims in B2B notes ([40952f8](https://github.com/drumandbytes/delistd/commit/40952f88d456782f0a4e64c7be458dcdb283e68a))
* **brokers:** tidy the IAB recheck and its weekly check ([42869e3](https://github.com/drumandbytes/delistd/commit/42869e30eae87a370a70f22d14699d7641425db8))
* **brokers:** update Lead411, ProspectBase and Kaspr removal routes ([905e1f5](https://github.com/drumandbytes/delistd/commit/905e1f5618683a5eb5f98d244bb6d14b71054814))
* **brokers:** update the Firmen-Radar privacy address ([5a03426](https://github.com/drumandbytes/delistd/commit/5a034264b051ae45aed12ed7100f1c233786a59f)), refs [#593](https://github.com/drumandbytes/delistd/issues/593)
* **brokers:** use the rights contact in the Business118 privacy notice ([548f81a](https://github.com/drumandbytes/delistd/commit/548f81a31a5519ae40de4458d17ed7be6b56c7d1))
* **browser:** bound the wait for Chrome to attach and retry once with a fresh process ([c3a2783](https://github.com/drumandbytes/delistd/commit/c3a27835f87d6e58756e87dc409b40cd8a52ece5))
* **browser:** fill textareas and submit typeless buttons, bump chromedp to 0.24.7 ([f19b2ff](https://github.com/drumandbytes/delistd/commit/f19b2ff10f9d7c026370577e109477066445ed3d))
* **browser:** type with our own SendKeys to dodge a data race inside chromedp ([76264e0](https://github.com/drumandbytes/delistd/commit/76264e076ddc1ee1a473b090f8d048231d167d55))
* **complaint:** state both KVKK complaint limits in the warning ([3ece0d9](https://github.com/drumandbytes/delistd/commit/3ece0d94e8f3ed4d8d0701692252bdfe08f9cb36))
* **config:** register the 3.2 settings and stop the inbox form dropping them ([a377fad](https://github.com/drumandbytes/delistd/commit/a377fadcf654600d1fd22c6eec2e3e74466cdac7))
* **docs:** list all 18 local-law countries in the settings, history, getting-started, FAQ and parity text ([eb754fb](https://github.com/drumandbytes/delistd/commit/eb754fbf2aa5fbe36a910202a3df401aa2e36e72))
* **docs:** rename the UK regulator to the Information Commission (ICO) ([e6fbf25](https://github.com/drumandbytes/delistd/commit/e6fbf25425e75e51e52eedb44276a96699cb5b8b))
* **email:** don't resend a letter whose final SMTP reply was lost ([d41dfe5](https://github.com/drumandbytes/delistd/commit/d41dfe58a1697f46be094744cf71e38972650794)), refs [#508](https://github.com/drumandbytes/delistd/issues/508)
* **evidence:** rebuild sent letters with the full profile regardless of minimal_details ([d03e7e9](https://github.com/drumandbytes/delistd/commit/d03e7e9bcfeb1ed13df6ddc480f8b1a6b0c27726))
* **history:** resolve a relative database path before building the SQLite URI ([8f22701](https://github.com/drumandbytes/delistd/commit/8f227019df3db5e31fb91b95bbc89bfcc7eb645b))
* **i18n:** bring the es-419 commands doc in line with the English local-law list and schedule text ([e30fb22](https://github.com/drumandbytes/delistd/commit/e30fb2202b804666313af7ee8b6c9d645577cdf4))
* **i18n:** correct the still-listed UI wording after the native-style language review ([b24bd73](https://github.com/drumandbytes/delistd/commit/b24bd73467d301fcb386c03aee307c879053c6fe))
* **i18n:** correct the Turkish, Hungarian and Japanese follow-up and ID texts ([aa06e48](https://github.com/drumandbytes/delistd/commit/aa06e485061c2e84f8ca161e23e16857b5f52032))
* **i18n:** correct wording found by back-translating the new strings ([11519c2](https://github.com/drumandbytes/delistd/commit/11519c2be61b040f2e0b76fd2e1e5821312210b3))
* **i18n:** formal register for the settings strings added in the config parity work ([33d7d4a](https://github.com/drumandbytes/delistd/commit/33d7d4a001045c5301a482e3f87f9a6489cd7fcf))
* **i18n:** isolate template tokens in right-to-left pages so {{.FullName}} is not mirrored ([7860d47](https://github.com/drumandbytes/delistd/commit/7860d4719c9c6cbde6a2b690ab70677654c9e837))
* **i18n:** update the ar UI catalog, docs and site pages ([b4f71e5](https://github.com/drumandbytes/delistd/commit/b4f71e505ee94b7c1094dc1391420de66f2696cc))
* **i18n:** update the bg UI catalog, docs and site pages ([6c938cd](https://github.com/drumandbytes/delistd/commit/6c938cd1719bc54720c5f2fa3b10a16299c18a52))
* **i18n:** update the cs UI catalog, docs and site pages ([c7de43e](https://github.com/drumandbytes/delistd/commit/c7de43eb72918a7771e603fa61e60c05e5c83f6c))
* **i18n:** update the da UI catalog, docs and site pages ([c118057](https://github.com/drumandbytes/delistd/commit/c1180572a3566b56e0617fc4f60750dcbd80fd76))
* **i18n:** update the de UI catalog, docs and site pages ([cc1caf6](https://github.com/drumandbytes/delistd/commit/cc1caf620f7f43d98a085e0afc0feb0846aa52fc))
* **i18n:** update the el UI catalog, docs and site pages ([a98b91c](https://github.com/drumandbytes/delistd/commit/a98b91c3d75a606ea39a5134c528c99ef70f83a0))
* **i18n:** update the es UI catalog, docs and site pages ([cee8677](https://github.com/drumandbytes/delistd/commit/cee8677acc26aa7e46cd490d4f3d0ba81cbbfb1a))
* **i18n:** update the es-419 UI catalog, docs and site pages ([02afc72](https://github.com/drumandbytes/delistd/commit/02afc72985ebb94b9bb769eb707506101d5a08ae))
* **i18n:** update the et UI catalog, docs and site pages ([d4c3423](https://github.com/drumandbytes/delistd/commit/d4c3423e13d12246a0b3b3a57b8750903547ded7))
* **i18n:** update the fi UI catalog, docs and site pages ([9043f22](https://github.com/drumandbytes/delistd/commit/9043f227f1275f2d143bd5417bf6eb2a9628e613))
* **i18n:** update the fr UI catalog, docs and site pages ([c380596](https://github.com/drumandbytes/delistd/commit/c380596028bf0b57464902b93d3aa030b0c7edf1))
* **i18n:** update the hr UI catalog, docs and site pages ([25d8468](https://github.com/drumandbytes/delistd/commit/25d84686d980a21b0375630d01c81963b171055b))
* **i18n:** update the hu UI catalog, docs and site pages ([3943ede](https://github.com/drumandbytes/delistd/commit/3943ede10ac5f3522d4401f1cec1d9d3c45f8628))
* **i18n:** update the id UI catalog, docs and site pages ([7cf1d3e](https://github.com/drumandbytes/delistd/commit/7cf1d3ed623774077ff9027a94869e93cbda0bcb))
* **i18n:** update the is UI catalog, docs and site pages ([d6c2456](https://github.com/drumandbytes/delistd/commit/d6c245647c2afc3fd5da072e281b9a3b040b116f))
* **i18n:** update the it UI catalog, docs and site pages ([5cf3c1a](https://github.com/drumandbytes/delistd/commit/5cf3c1ae54eaeb39310e78c8c22e258842d5e452))
* **i18n:** update the ja UI catalog, docs and site pages ([4517d62](https://github.com/drumandbytes/delistd/commit/4517d6202c3b37cdeca47afcfba42d8a619822e0))
* **i18n:** update the ko UI catalog, docs and site pages ([62ed33d](https://github.com/drumandbytes/delistd/commit/62ed33d82fbac22f067b5010271957ad457ebff2))
* **i18n:** update the lt UI catalog, docs and site pages ([026daac](https://github.com/drumandbytes/delistd/commit/026daacecc0e45ae1934e8ad6f5107a20bf956f3))
* **i18n:** update the lv UI catalog, docs and site pages ([0efc787](https://github.com/drumandbytes/delistd/commit/0efc787ae068bf8bbada9a3b27d15be5e8e8895e))
* **i18n:** update the ms UI catalog, docs and site pages ([177ed69](https://github.com/drumandbytes/delistd/commit/177ed691cf640bd4586de604156bde8b848a96b0))
* **i18n:** update the nl UI catalog, docs and site pages ([1cf87f2](https://github.com/drumandbytes/delistd/commit/1cf87f256c49077c414c55b428ae0a5e4fb285f6))
* **i18n:** update the no UI catalog, docs and site pages ([1970082](https://github.com/drumandbytes/delistd/commit/19700827881b9711fdaf521826c44a42c8a5758c))
* **i18n:** update the pl UI catalog, docs and site pages ([d4cb0cb](https://github.com/drumandbytes/delistd/commit/d4cb0cb85e847567ffcf1fdefb443a5862e01fed))
* **i18n:** update the pt UI catalog, docs and site pages ([47b0eda](https://github.com/drumandbytes/delistd/commit/47b0eda0973920a4037e302094766eba995f2c23))
* **i18n:** update the pt-br UI catalog, docs and site pages ([00dd214](https://github.com/drumandbytes/delistd/commit/00dd214d7e704314792eb019a480ab7605597192))
* **i18n:** update the ro UI catalog, docs and site pages ([93ff6b8](https://github.com/drumandbytes/delistd/commit/93ff6b872382b934ad3716163b84715582e3689e))
* **i18n:** update the ru UI catalog, docs and site pages ([6cfd72b](https://github.com/drumandbytes/delistd/commit/6cfd72bdb656c7c2ba04e8f4495cbc7eae209c98))
* **i18n:** update the sk UI catalog, docs and site pages ([956872b](https://github.com/drumandbytes/delistd/commit/956872b1ff23b20f96972f6600401fd33289219f))
* **i18n:** update the sl UI catalog, docs and site pages ([3284856](https://github.com/drumandbytes/delistd/commit/328485613a08e30549e1794e1bd4a1e8ed3875ab))
* **i18n:** update the sv UI catalog, docs and site pages ([148b2e2](https://github.com/drumandbytes/delistd/commit/148b2e2d3ad502e6320ac0221133132000e58951))
* **i18n:** update the tr UI catalog, docs and site pages ([fb141c1](https://github.com/drumandbytes/delistd/commit/fb141c11467bcab9d2f6f6c23392df39ede2f25a))
* **i18n:** update the vi UI catalog, docs and site pages ([90036d8](https://github.com/drumandbytes/delistd/commit/90036d89e5e99edb82e0f4784b8c90d35614e58d))
* **i18n:** update the zh UI catalog, docs and site pages ([791d301](https://github.com/drumandbytes/delistd/commit/791d301129668bec1650df2a5e2286d28ab5d48f))
* **i18n:** use a neutral Japanese term for the shared History page strings ([ce479ad](https://github.com/drumandbytes/delistd/commit/ce479ade95efee0913e19dbd2510b47cf97c92d7))
* **i18n:** use local GDPR terms and consistent register and bounce wording ([73bbf39](https://github.com/drumandbytes/delistd/commit/73bbf397b5f4715c16ba9e19e3099442dc682d38))
* **i18n:** use the formal register in the web UI text for Italian, Polish, Estonian, German, Spanish, Dutch and Romanian ([5f06ef6](https://github.com/drumandbytes/delistd/commit/5f06ef69ced26878cd3a3e74206adc533140fbf8))
* **i18n:** use the neutral complaint-document wording in the remaining Japanese strings ([baa41d2](https://github.com/drumandbytes/delistd/commit/baa41d295c7b68bdbeb34c61f1f36e25a2821c1d))
* **inbox:** accept iCloud's authentication results only as a complete block ([6a263a5](https://github.com/drumandbytes/delistd/commit/6a263a5bba5a64d4ba5a54550fec417a394a5c94))
* **inbox:** drop the unsourced Fastmail authserv-id ([81016fe](https://github.com/drumandbytes/delistd/commit/81016fe61ef8d7a8497984710dbd0d0fb074dbcf))
* **inbox:** read iCloud's separate authentication result headers ([e5e0491](https://github.com/drumandbytes/delistd/commit/e5e049132c486f7a6904271127067081cc10c91f)), refs [#572](https://github.com/drumandbytes/delistd/issues/572)
* **inbox:** recognise confirmation links, opt-outs and two acknowledgments ([d083bf4](https://github.com/drumandbytes/delistd/commit/d083bf4caf3c4e38d481a06b82a05eaa175141df))
* **inbox:** report a failed archive of an attached reply and hide filed mail from the list ([84007ad](https://github.com/drumandbytes/delistd/commit/84007adeb4637472cce9da5f101e4e9bf4762448)), refs [#448](https://github.com/drumandbytes/delistd/issues/448)
* **inbox:** return not-connected instead of dereferencing a nil client when tidying account replies ([c0b8531](https://github.com/drumandbytes/delistd/commit/c0b853149132b293a80a1010b53544311413ea26))
* **inbox:** stop guessing account reply matches ([4f0f10c](https://github.com/drumandbytes/delistd/commit/4f0f10c67babdb03dc0d6db0df7c35b2c000b97d))
* **inbox:** trust only Authentication-Results ids with a public source ([8e4bfde](https://github.com/drumandbytes/delistd/commit/8e4bfdeaa1ce9a39b0871af8e3ae6547704347f7))
* **letters:** align the GDPR and local-law letters with the statute wording in every language ([a5debc2](https://github.com/drumandbytes/delistd/commit/a5debc2525e77d05635c97098c2e685612403c6b))
* **letters:** drop the s. 35K citation and keep the s. 26 and DPP 2(2) wording apart in the Hong Kong letter ([4412b6b](https://github.com/drumandbytes/delistd/commit/4412b6bdada42f3f82e27f9569e49711d459955a))
* **letters:** frame HK s. 26 as the controller's duty, condition s. 35L and order the access request first ([f4644c6](https://github.com/drumandbytes/delistd/commit/f4644c64d7cc46fc807093b69fd719d0dafcddc7))
* **letters:** make the UK follow-up a section 164A complaint and tighten its wording ([9f0992f](https://github.com/drumandbytes/delistd/commit/9f0992f8705c571f3c4c1f8693497551ebe41bed))
* **letters:** name the Japan complaint output a phone memo in the file name and CLI hint ([b95dcc9](https://github.com/drumandbytes/delistd/commit/b95dcc986edab034848709d7d64ba054acdf6fa8))
* **letters:** stop sending the KVKK follow-up after day 53 of the original request ([053eb90](https://github.com/drumandbytes/delistd/commit/053eb9072fbd04514720938db646fa8ec4d0a0f0))
* **letters:** tighten the Turkish KVKK letters and print the postal address in the follow-up ([4dab130](https://github.com/drumandbytes/delistd/commit/4dab13051d61b84f0ef5689cee8fda9c5a510cbc))
* **listed:** sanitize listing-check notes in one place ([d532212](https://github.com/drumandbytes/delistd/commit/d532212bb973444cb3f6f297ab594a1867f47aaf))
* **mcp:** advertise arrays and objects in results, not null unions ([01c9660](https://github.com/drumandbytes/delistd/commit/01c96608fb2946fbf040ec3c6d8843e2f88c262d))
* **mcp:** drop ui_task_id from tool results ([95d0297](https://github.com/drumandbytes/delistd/commit/95d02974991d08c262ad4c161d508f4c8d3e5909))
* **mcp:** give list_brokers a stable snake_case output ([163259c](https://github.com/drumandbytes/delistd/commit/163259cfe65a03112dc2d65ec22a5d645969e221))
* **mcp:** keep tool schemas plain so every client accepts them ([eb4d96d](https://github.com/drumandbytes/delistd/commit/eb4d96d47c92344e2a4dfc6fe28b9946b24f0b74))
* **mcp:** leave next_offset out on the last page of a list ([433a369](https://github.com/drumandbytes/delistd/commit/433a3692d1aaf86d538c1708cbcea35ae6f2537e))
* **mcp:** name the batch id batch_id everywhere ([c86c2d8](https://github.com/drumandbytes/delistd/commit/c86c2d8b3021e032f1bb1cda1ff6effc70e3fcdd))
* **mcp:** refuse mcp approve unless stdin is a real terminal ([667f3af](https://github.com/drumandbytes/delistd/commit/667f3afc24b4e3f55064563a6f31b2290175419d))
* **mcp:** rename send_request to send_email and give it one result shape ([7825cb8](https://github.com/drumandbytes/delistd/commit/7825cb8ac3ca6d04e96d49c70851f7605d471fee))
* **mcp:** say who the retry reason is for and drop the missing decline path ([4feeb3b](https://github.com/drumandbytes/delistd/commit/4feeb3b567455ab6e3249b976ed91298390d0ff6))
* **mcp:** treat 'has not been received' as a failed submission, not a receipt ([6620335](https://github.com/drumandbytes/delistd/commit/6620335ed0817d57fe7809954d4718f93ee14b09))
* **mcp:** write the demo config in the current format ([cb04749](https://github.com/drumandbytes/delistd/commit/cb04749345289a0c9226ecccabc92e691d3b9f39))
* **pipeline:** list confirmation links and close tasks once a broker is done ([bcdc92e](https://github.com/drumandbytes/delistd/commit/bcdc92e47fbf94ddbdacb7d6a2d870faef3a2ce4))
* **profile:** keep a custom provider's inbox on a partial mail edit ([0af43b4](https://github.com/drumandbytes/delistd/commit/0af43b4111fc4f9353388ec1a515166d113e62f5))
* **site:** announce Latin American Spanish with country codes Google accepts ([c1335d2](https://github.com/drumandbytes/delistd/commit/c1335d291fb73b22c6a43a8f0173d6977eba252a))
* **site:** correct the DROP deadline to 45 days in the ignored-broker guide ([52f1ed7](https://github.com/drumandbytes/delistd/commit/52f1ed761b6c1eeb95bccf5509fed68d7d2c8bdd))
* **site:** correct translations of the device-ID sentences ([2809990](https://github.com/drumandbytes/delistd/commit/2809990e4e92a5263c60a8a1b4a766f0c043b81b))
* **site:** ellipsize the nav search label with the full text in its title ([7a655a4](https://github.com/drumandbytes/delistd/commit/7a655a4aea8100b44e54bdd96cf863add5ba7521))
* **site:** give the real prices of Incogni and DeleteMe on the home page ([47b7cf5](https://github.com/drumandbytes/delistd/commit/47b7cf5fff33c88fe7c5dfe51f7c30358d84edab))
* **site:** keep the header on one line at 1280 px in every language ([a48ffc6](https://github.com/drumandbytes/delistd/commit/a48ffc64eace2ba71562a495cbd816e24363b355))
* **site:** keep the header on one row and mark English-only links ([46d4f74](https://github.com/drumandbytes/delistd/commit/46d4f74052872432eabfe88c6eee98adaf0a08ce))
* **site:** keep the Japanese header on one line at 1024 px ([ada8298](https://github.com/drumandbytes/delistd/commit/ada82980caf8f24e10ee808c27ce6dff67ab4ce5))
* **site:** keep the nav search label readable by letting the nav wrap ([ecdaf9d](https://github.com/drumandbytes/delistd/commit/ecdaf9de3f741fec8433950f1f162b0d6b5d4276))
* **site:** match the upgrade notice's translations to each file's form of address ([daa53f6](https://github.com/drumandbytes/delistd/commit/daa53f619bc47208b746fdcd2e1a1afa87304518))
* **site:** move the upgrade notice below the hero ([dca7194](https://github.com/drumandbytes/delistd/commit/dca71940f02b68f747213d4466251989ad58633c))
* **site:** only follow /docs/ paths from the version picker ([1b663b9](https://github.com/drumandbytes/delistd/commit/1b663b9a72a7ec1cfd6986ec7c40faa69ebba9c8))
* **site:** pre-ship fixes for translated guides ([f29178c](https://github.com/drumandbytes/delistd/commit/f29178c1400d1fd78ee3a5e5e693d2f1ce9a4470))
* **site:** resolve the version picker target as a URL and check its origin ([5a4840f](https://github.com/drumandbytes/delistd/commit/5a4840f59275d46a3e234457b8f39f9656402123))
* **site:** say 800+ brokers in the share image ([51066e4](https://github.com/drumandbytes/delistd/commit/51066e4f04532d4212c4adc1ae8180baddef1209))
* **site:** say details leave your computer only when you send them to a broker ([ae92437](https://github.com/drumandbytes/delistd/commit/ae924373518071c759cfe15294bc4b5b2b3aace3))
* **site:** send a Content-Security-Policy and drop the inline onchange handler ([260ad93](https://github.com/drumandbytes/delistd/commit/260ad93ff5522be77aa3787daea46ed672ccac12))
* **site:** stop publishing broker notes and say whose data a broker holds ([e620022](https://github.com/drumandbytes/delistd/commit/e62002278f0d12d9cccef7edcd46afcea5784021))
* **site:** the analytics beacon reports to the site's own origin, so connect-src needs no extra host ([31788a3](https://github.com/drumandbytes/delistd/commit/31788a31d1355eff4a78a19ec4dedc16a85af32b))
* **site:** update the /try tour strings in every language ([5507daf](https://github.com/drumandbytes/delistd/commit/5507dafa6ab2a278ebd1d3eea671397b75a716b4))
* **site:** use the formal register in the guide and directory text ([a36eb5c](https://github.com/drumandbytes/delistd/commit/a36eb5cc9a2076d7782b651fa4af2b55f0abd0cb))
* **site:** use the formal register on the Polish, Chinese, Bulgarian and Romanian pages ([ca96db8](https://github.com/drumandbytes/delistd/commit/ca96db87b0773953be57e90b19f4a750fb4ee790))
* **template:** align the CPA letter and evidence wording with C.R.S. 6-1-1306 ([7842566](https://github.com/drumandbytes/delistd/commit/7842566d4ed845c9137aec4264d8e19d57a03188))
* **template:** cite Rule 4.06(D)(i) for the suppression record ([84e44a6](https://github.com/drumandbytes/delistd/commit/84e44a68c2db48989a60983affa544add1e4de3d))
* **template:** cite the CPA rules for suppression, processors, authentication and withheld data ([af40481](https://github.com/drumandbytes/delistd/commit/af40481214ebcce0e0e1f8b61db89d5cdabaf6ae))
* **template:** tighten the CPA letter after legal review ([f7db798](https://github.com/drumandbytes/delistd/commit/f7db798c3a39fb1d256862f5e71db40417c2a330))
* **web:** ask before every send on the Brokers page ([c3de061](https://github.com/drumandbytes/delistd/commit/c3de0611cc5270aa14ec42a71d5cb5aeb2924273))
* **web:** cap form controls at their container width so a long country list cannot widen the page ([dfb1553](https://github.com/drumandbytes/delistd/commit/dfb1553f61f65d767819c601fc300dd870c849af))
* **web:** compare the listing-check date in UTC, as the store keeps it ([9b48f33](https://github.com/drumandbytes/delistd/commit/9b48f330a6b7484ded8b8daad99f226d15590384))
* **web:** count the verified list without the region setting when Europe is preselected ([a3f474f](https://github.com/drumandbytes/delistd/commit/a3f474fe7f7c29e8981edf0f71e096e047abcfb8))
* **web:** handle an unknown reply id in pipeline reply-adid ([cc79187](https://github.com/drumandbytes/delistd/commit/cc791870a298bc90bc11ac3aa7f4e00d813c123a))
* **web:** keep an open Check if listed panel open when the broker list is searched or filtered ([da70d82](https://github.com/drumandbytes/delistd/commit/da70d82d0c896755ff3ecfbc1ad22cf13f686dc3))
* **web:** keep every @ readable in the mail-app link ([ff18e1d](https://github.com/drumandbytes/delistd/commit/ff18e1dc5c088edaa6290f02354f965221e6e89c))
* **web:** keep the Pipeline hover tips on screen and hide them on phones ([6694519](https://github.com/drumandbytes/delistd/commit/66945198985c5f1079f57280441a88b3a9f47ac9))
* **web:** leave the address and phone out when minimal details are chosen before the first send ([0347cc7](https://github.com/drumandbytes/delistd/commit/0347cc7adf44daaa061ec05027b19848f73f0ccc))
* **web:** let account notes break long words instead of clipping in the card ([9e2a4c5](https://github.com/drumandbytes/delistd/commit/9e2a4c55aa450c079bdbb96cfea081a30bc099f5))
* **web:** let the buttons beside a page title wrap ([0fac667](https://github.com/drumandbytes/delistd/commit/0fac66750e90a914eaa3a5922e811bd2a65f2a32))
* **web:** name Hong Kong in the local-law Settings text in all languages ([af8ac4b](https://github.com/drumandbytes/delistd/commit/af8ac4bfad7c5d4162f163ee6c798e1ac7f28bef))
* **web:** name the Turkish KVKK follow-up in the follow-up Settings text, config example, README and docs in all languages ([f99b9c5](https://github.com/drumandbytes/delistd/commit/f99b9c5e44ae85535363069d7d25ab18db4fc4ab))
* **web:** remove the unused send-history confirm string ([7c491e5](https://github.com/drumandbytes/delistd/commit/7c491e5ee5d3808b0b3630e3853a7251a7ea0f39))
* **web:** require a reply type, and keep an older reply from moving the stage back ([cf6f35c](https://github.com/drumandbytes/delistd/commit/cf6f35cb571857f231023cf31c1d68479209b4f3))
* **web:** resolve the scheduled run's binary before the goroutine ([0fca0ad](https://github.com/drumandbytes/delistd/commit/0fca0ad691e11fcc85aae0977546fdb59fef432d))
* **web:** say the shipped Microsoft app is publisher-verified in the sign-in note ([a5dff92](https://github.com/drumandbytes/delistd/commit/a5dff922ee99e25f00d611cf322e8a4aeb1a3095))
* **web:** set the Secure cookie flag when served over TLS ([676959e](https://github.com/drumandbytes/delistd/commit/676959e69680bfa4a99859e2e594206aab1a8d9b))
* **web:** show a failed account email as failed on the composer ([4679816](https://github.com/drumandbytes/delistd/commit/467981687d285fe4461324ffd6cfb064fc0c3c8f))
* **web:** show Retry Failed only after a failure and leave the danger zone unticked ([24fded9](https://github.com/drumandbytes/delistd/commit/24fded9afd22712c9043f54f20ba8f090ca00fe8))
* **web:** show the still-listed check date as ISO 8601 so translated lines no longer carry an English date ([badc556](https://github.com/drumandbytes/delistd/commit/badc5562c476f49841fd6e8ae684389ffc2a6c94))
* **web:** skip the new-checklist question after a first setup ([d0a3168](https://github.com/drumandbytes/delistd/commit/d0a3168f98aaa0e9551e7f69223f024e74eee2e6))
* **web:** state the real wait before a broker is emailed again ([991c914](https://github.com/drumandbytes/delistd/commit/991c9147a90250ee8509bd11c1a42136835656c1))
* **web:** stop the pages scrolling sideways on narrow and split screens ([71a7768](https://github.com/drumandbytes/delistd/commit/71a7768cbb986a37cbedde996c68584d5e95f2d0))
* **web:** wrap long button labels on narrow screens ([57b04ff](https://github.com/drumandbytes/delistd/commit/57b04ffdde7ac7a0981593e83266fb0631628680))
* **web:** wrap long stat labels on the pipeline page ([358c68d](https://github.com/drumandbytes/delistd/commit/358c68db3eeef129eb62cc24a3d61c674ee8b8d9))
* **web:** wrap Pipeline controls and notice actions ([6e5412f](https://github.com/drumandbytes/delistd/commit/6e5412f0181d3b21a18c109906eccc4d8af8c116))
* **web:** write the other Danger Zone labels in sentence case ([b5726d1](https://github.com/drumandbytes/delistd/commit/b5726d15a10ceb8df286c0ecff85533da291705d))
* **web:** write the still-listed Danger Zone label in sentence case ([0151761](https://github.com/drumandbytes/delistd/commit/0151761b32dc2c333e851263b590286a44a94ea0))


### Performance Improvements

* **inbox:** fetch the mailbox once per scan for broker and account replies ([89bb2d4](https://github.com/drumandbytes/delistd/commit/89bb2d4d3c730d6f9e329d01c5e4b44368b1801f))

## [3.10.5](https://github.com/drumandbytes/delistd/compare/v3.10.4...v3.10.5) (2026-12-31)


### Bug Fixes

* **brokers:** clarify the Snov.io GDPR and CCPA contact routes ([5e8920d](https://github.com/drumandbytes/delistd/commit/5e8920d171b2b5219ce9812505518968e13cbb69))
* **brokers:** distinguish EproDirect GDPR contacts from its California form ([d502afb](https://github.com/drumandbytes/delistd/commit/d502afb46f0996c4560c932737debcde8f1ba508))
* **brokers:** document the European request route for Marinus Analytics ([e96fb02](https://github.com/drumandbytes/delistd/commit/e96fb024a05e1aa6a15faed0be9cf51bdf266012))
* **brokers:** link both Choreograph preference portals from the global entry ([5bfbe8b](https://github.com/drumandbytes/delistd/commit/5bfbe8b822a75690e14a4bec8da57ef2475903df))
* **brokers:** point Prospeo to its live opt-out form ([84d5387](https://github.com/drumandbytes/delistd/commit/84d538786efbc7915b9e603393c35a42429ff9e2))
* **brokers:** replace the retired PMDSC mailbox in both lists ([dfbe303](https://github.com/drumandbytes/delistd/commit/dfbe303d8ad1ea4c9657f89ba06333670b461183))
* **brokers:** restore the US region for VIZIO using its own privacy policy ([e5d6963](https://github.com/drumandbytes/delistd/commit/e5d69637c603ccf70e9572aa70f3f28a5cd09182))
* **brokers:** use the rights contact in the Business118 privacy notice ([548f81a](https://github.com/drumandbytes/delistd/commit/548f81a31a5519ae40de4458d17ed7be6b56c7d1))

## [3.10.4](https://github.com/drumandbytes/delistd/compare/v3.10.3...v3.10.4) (2026-12-31)


### Bug Fixes

* **brokers:** note that the Clodura.AI web form needs a recheck ([edc1822](https://github.com/drumandbytes/delistd/commit/edc1822843654ad245f6db8bc90db3c3aa102fb1)), refs [#598](https://github.com/drumandbytes/delistd/issues/598)
* **brokers:** stop emailing Sonobi, whose privacy mailbox is inactive ([d1b25a2](https://github.com/drumandbytes/delistd/commit/d1b25a25e0b2db525734d52804b5b0b7d062fc5c)), refs [#592](https://github.com/drumandbytes/delistd/issues/592)
* **brokers:** update the Firmen-Radar privacy address ([5a03426](https://github.com/drumandbytes/delistd/commit/5a034264b051ae45aed12ed7100f1c233786a59f)), refs [#593](https://github.com/drumandbytes/delistd/issues/593)

## [3.10.3](https://github.com/drumandbytes/delistd/compare/v3.10.2...v3.10.3) (2026-12-31)


### Bug Fixes

* **web:** leave the address and phone out when minimal details are chosen before the first send ([0347cc7](https://github.com/drumandbytes/delistd/commit/0347cc7adf44daaa061ec05027b19848f73f0ccc))

## [3.10.2](https://github.com/drumandbytes/delistd/compare/v3.10.1...v3.10.2) (2026-12-31)


### Bug Fixes

* **inbox:** recognise confirmation links, opt-outs and two acknowledgments ([d083bf4](https://github.com/drumandbytes/delistd/commit/d083bf4caf3c4e38d481a06b82a05eaa175141df))
* **pipeline:** list confirmation links and close tasks once a broker is done ([bcdc92e](https://github.com/drumandbytes/delistd/commit/bcdc92e47fbf94ddbdacb7d6a2d870faef3a2ce4))

## [3.10.1](https://github.com/drumandbytes/delistd/compare/v3.10.0...v3.10.1) (2026-12-31)


### Bug Fixes

* **inbox:** accept iCloud's authentication results only as a complete block ([6a263a5](https://github.com/drumandbytes/delistd/commit/6a263a5bba5a64d4ba5a54550fec417a394a5c94))
* **inbox:** read iCloud's separate authentication result headers ([e5e0491](https://github.com/drumandbytes/delistd/commit/e5e049132c486f7a6904271127067081cc10c91f)), refs [#572](https://github.com/drumandbytes/delistd/issues/572)

## [3.10.0](https://github.com/drumandbytes/delistd/compare/v3.9.3...v3.10.0) (2026-12-29)


### Features

* **site:** translate the home page title into every language ([6f6c257](https://github.com/drumandbytes/delistd/commit/6f6c257a7a1d1f64292b34b5174e8fcccee4c810))


### Bug Fixes

* **brokers:** recheck the last 12 IAB vendors with a may-match-nothing note ([f652f54](https://github.com/drumandbytes/delistd/commit/f652f54310f95605996443bd9c2b104ee3b58d1d))
* **brokers:** recheck the other 46 IAB vendors we email ([4f2d8a8](https://github.com/drumandbytes/delistd/commit/4f2d8a887d647917d70a3ee77fd1e4cb0be05288))
* **brokers:** stop emailing 8pod, which profiles by cookie ID only ([f558e2c](https://github.com/drumandbytes/delistd/commit/f558e2c2c96e350d8ca44a85cdea0351ade30342))
* **site:** announce Latin American Spanish with country codes Google accepts ([c1335d2](https://github.com/drumandbytes/delistd/commit/c1335d291fb73b22c6a43a8f0173d6977eba252a))
* **site:** say 800+ brokers in the share image ([51066e4](https://github.com/drumandbytes/delistd/commit/51066e4f04532d4212c4adc1ae8180baddef1209))

## [3.9.3](https://github.com/drumandbytes/delistd/compare/v3.9.2...v3.9.3) (2026-12-28)


### Bug Fixes

* **audit:** stop opening IAB review PRs that have nothing to review ([3e02aeb](https://github.com/drumandbytes/delistd/commit/3e02aeb2c27b9ddbb35941ad07a5ac1013c8ff3f))
* **brokers:** mark Thunder Monetization as global and correct its note ([2954308](https://github.com/drumandbytes/delistd/commit/29543086acf66017eec155b0738dfefb56362dbe))

## [3.9.2](https://github.com/drumandbytes/delistd/compare/v3.9.1...v3.9.2) (2026-12-28)


### Bug Fixes

* **brokers:** remove North American Direct Marketing at its request ([8df2fd3](https://github.com/drumandbytes/delistd/commit/8df2fd3c92f8aca1b936cac8bf6b04f3e0dda99c))

## [3.9.1](https://github.com/drumandbytes/delistd/compare/v3.9.0...v3.9.1) (2026-12-28)


### Bug Fixes

* **brokers:** remove Happydemics and stop emailing 24 ad vendors that hold no names or emails ([4ce1321](https://github.com/drumandbytes/delistd/commit/4ce13212a3237d005dd05f4386ddca1e73706266))

## [3.9.0](https://github.com/drumandbytes/delistd/compare/v3.8.4...v3.9.0) (2026-12-27)


### Features

* **brokers:** add euro-pro, demda, besurance-his and akv-europa ([983cc74](https://github.com/drumandbytes/delistd/commit/983cc7431d5b0997ca1455c5c0c61ac38e5c0969))
* **brokers:** add recruitbot ([1b188f4](https://github.com/drumandbytes/delistd/commit/1b188f44ce7d01f13f643774770a38809f0eb3e9))
* **cli:** group broker and bounce commands, fold status into pipeline ([909b7e5](https://github.com/drumandbytes/delistd/commit/909b7e5cd7646abcd025c3aec773b23cb9941551))


### Bug Fixes

* **mcp:** write the demo config in the current format ([cb04749](https://github.com/drumandbytes/delistd/commit/cb04749345289a0c9226ecccabc92e691d3b9f39))
* **site:** give the real prices of Incogni and DeleteMe on the home page ([47b7cf5](https://github.com/drumandbytes/delistd/commit/47b7cf5fff33c88fe7c5dfe51f7c30358d84edab))
* **site:** keep the header on one row and mark English-only links ([46d4f74](https://github.com/drumandbytes/delistd/commit/46d4f74052872432eabfe88c6eee98adaf0a08ce))
* **site:** move the upgrade notice below the hero ([dca7194](https://github.com/drumandbytes/delistd/commit/dca71940f02b68f747213d4466251989ad58633c))
* **web:** ask before every send on the Brokers page ([c3de061](https://github.com/drumandbytes/delistd/commit/c3de0611cc5270aa14ec42a71d5cb5aeb2924273))
* **web:** let the buttons beside a page title wrap ([0fac667](https://github.com/drumandbytes/delistd/commit/0fac66750e90a914eaa3a5922e811bd2a65f2a32))
* **web:** show Retry Failed only after a failure and leave the danger zone unticked ([24fded9](https://github.com/drumandbytes/delistd/commit/24fded9afd22712c9043f54f20ba8f090ca00fe8))
* **web:** skip the new-checklist question after a first setup ([d0a3168](https://github.com/drumandbytes/delistd/commit/d0a3168f98aaa0e9551e7f69223f024e74eee2e6))
* **web:** state the real wait before a broker is emailed again ([991c914](https://github.com/drumandbytes/delistd/commit/991c9147a90250ee8509bd11c1a42136835656c1))
* **web:** stop the pages scrolling sideways on narrow and split screens ([71a7768](https://github.com/drumandbytes/delistd/commit/71a7768cbb986a37cbedde996c68584d5e95f2d0))

## [3.8.4](https://github.com/drumandbytes/delistd/compare/v3.8.3...v3.8.4) (2026-12-26)


### Bug Fixes

* **brokers:** remove B2B-Datenbank.de at the company's request ([b347c98](https://github.com/drumandbytes/delistd/commit/b347c98cb95060864d010b26d17cb133278d670a))

## [3.8.3](https://github.com/drumandbytes/delistd/compare/v3.8.2...v3.8.3) (2026-12-25)


### Bug Fixes

* **brokers:** send B2B-Datenbank.de requests to its data protection address, DE/AT/CH only ([a0b270c](https://github.com/drumandbytes/delistd/commit/a0b270c866b1e55240c7c5b17dca8377db7a1a0c))

## [3.8.2](https://github.com/drumandbytes/delistd/compare/v3.8.1...v3.8.2) (2026-12-25)


### Bug Fixes

* **brokers:** orange-click-media-commerce-ltd holds device IDs only ([6822956](https://github.com/drumandbytes/delistd/commit/682295680db024f46d19661b3cafea1cf77eeb3d))
* **brokers:** stop emailing 53 more IAB vendors that name no profiled people's contact details ([1ed6cdd](https://github.com/drumandbytes/delistd/commit/1ed6cdd2819436a115beea96fc07bb535633d60f))

## [3.8.1](https://github.com/drumandbytes/delistd/compare/v3.8.0...v3.8.1) (2026-12-24)


### Bug Fixes

* **site:** match the upgrade notice's translations to each file's form of address ([daa53f6](https://github.com/drumandbytes/delistd/commit/daa53f619bc47208b746fdcd2e1a1afa87304518))

## [3.8.0](https://github.com/drumandbytes/delistd/compare/v3.7.0...v3.8.0) (2026-12-24)


### Features

* **brokers:** add an optional search_url field with validation and a link builder ([aa5c167](https://github.com/drumandbytes/delistd/commit/aa5c16778097a932a2716810a0b6b8305dcb9a14))
* **brokers:** add email_countries and email Spokeo only from EU and EEA profiles ([c84c928](https://github.com/drumandbytes/delistd/commit/c84c9286942a3382cb1c81da59cecdc364675ed2))
* **brokers:** add the ai-provider category and verified AI company entries ([8cd90b1](https://github.com/drumandbytes/delistd/commit/8cd90b125f3eb01e7103ddf4c00b1dce82444872))
* **brokers:** add the verified Whitepages search link ([39c4e31](https://github.com/drumandbytes/delistd/commit/39c4e3199ad2ee19828632cfc608a77ac7f78cbd))
* **brokers:** add xAI, Midjourney and Perplexity, and update Meta AI contacts ([87c420f](https://github.com/drumandbytes/delistd/commit/87c420fa6dea5ff31b8845fc089af8893a934ba1))
* **cli:** add delistd listed to open search links and record still-listed checks ([e81c666](https://github.com/drumandbytes/delistd/commit/e81c666682c1bb237979f92451acb0c6dc8a9b34))
* **config:** make AI providers opt-in with options.ai_providers ([4e74b76](https://github.com/drumandbytes/delistd/commit/4e74b764e9585821f9ef7d9a56fb41241d4efea7))
* **config:** warn when a setup relies on something Delistd 4.0 removes ([d636860](https://github.com/drumandbytes/delistd/commit/d636860f08b7a95a9f784346d4ea2c955b05cbd1))
* **history:** record still-listed checks and shorten the resend wait after a listed one ([a57b525](https://github.com/drumandbytes/delistd/commit/a57b525f2516324df8ca29cd888257450d4f7881))
* **letters:** add an English GDPR letter for AI providers ([78c5aac](https://github.com/drumandbytes/delistd/commit/78c5aac88124b0f120bbe0b35bedafa4fec49391))
* **letters:** add Australian letters based on section 36(1) of the Privacy Act 1988 ([4b21952](https://github.com/drumandbytes/delistd/commit/4b219528ca0df9fd3f050afe479dea395e370c57))
* **mcp:** declare action, outcome and profile_field as enums in the input schemas ([c7e9c7b](https://github.com/drumandbytes/delistd/commit/c7e9c7ba65aadeb36b423c105ad472501b82c185))
* **mcp:** declare output schemas and pin the tool surface with a golden test ([94a588f](https://github.com/drumandbytes/delistd/commit/94a588fceba82c278505cb0805a67c1a2aa8fe96))
* **mcp:** express exactly-one-of and the batch size limits in the input schemas ([4e022c0](https://github.com/drumandbytes/delistd/commit/4e022c0328eb46a0eca44d30820b79c2be8e1bba))
* **site:** fold unresearched credit-bureau and background-check guides into two shared pages ([0f0de1d](https://github.com/drumandbytes/delistd/commit/0f0de1dbd8a33bb25c7fecfeac0a7bbc6b169aef))
* **site:** one guide for device-ID vendors instead of a page each ([0658494](https://github.com/drumandbytes/delistd/commit/06584949877be72235a0c08e80b6f50f2fa014f5))
* start new EEA and UK setups with European and worldwide brokers ([4843f80](https://github.com/drumandbytes/delistd/commit/4843f80aa5cf26a4d14295074fa342bb8e44d1b7))
* **web:** ask for a scope before a profile's first send, and say what sending does ([43a9205](https://github.com/drumandbytes/delistd/commit/43a920541b1f6fe931379ae3f143305874297883))
* **web:** check if still listed from the Brokers page, with a listed-again badge and dashboard counts ([e209f88](https://github.com/drumandbytes/delistd/commit/e209f884d0b8a435e1f2280813808bd8d3fc493d))
* **web:** offer the verified list as a smaller first send ([3c3f664](https://github.com/drumandbytes/delistd/commit/3c3f664c5717191e08fa6b3dcf556a0052d468b3))
* **web:** plain-words scope choice and a shorter first-send card ([01bddeb](https://github.com/drumandbytes/delistd/commit/01bddeb482c4b0bea578891167559c4e02d45053))
* **web:** point California residents to DROP in the template setting and document it ([9af7506](https://github.com/drumandbytes/delistd/commit/9af75065e530374249c02498a140ce2dee4b24d9))
* **web:** say that a no-data reply is normal and needs nothing ([a5198c9](https://github.com/drumandbytes/delistd/commit/a5198c99f18a41cc35c88866fc19cb96f11f5fbe))


### Bug Fixes

* **audit:** merge eight duplicate mailboxes (first-id-bidder, thunder HK, loopme, monocl-ab, equifax-marketing, tsg-holdco, customer-asset, la-poste-mediapost) ([1997e6b](https://github.com/drumandbytes/delistd/commit/1997e6b623ac0cd59aa9a3f52e13d43924d1bdb3))
* **audit:** remove three entries with no channel and a dead site, fix two stale URLs ([d33f289](https://github.com/drumandbytes/delistd/commit/d33f2890a6dc30d95258d5279fe069038df88a35))
* **authorities:** drop the unconfirmed article numbers from the Indonesia identity note ([2de1fc1](https://github.com/drumandbytes/delistd/commit/2de1fc1bc18263bb9b767673d46562bc02ceb6ff))
* **brokers:** apply email_countries to list-brokers, ID replies and the evidence report ([9cb1fe3](https://github.com/drumandbytes/delistd/commit/9cb1fe31df2fbb0e5039d94901f86ff07a8345e4))
* **brokers:** keep emailing Spokeo, which takes EU requests by email ([6db9f5d](https://github.com/drumandbytes/delistd/commit/6db9f5d3bbedbb5190c973f4829a1bd847535cbd))
* **brokers:** leave device-id-only brokers out of default lists ([75e96a8](https://github.com/drumandbytes/delistd/commit/75e96a89929265f8647e78040864e5292782eb9c))
* **brokers:** make Clearview form-only and correct the PimEyes opt-out URL ([55b1f71](https://github.com/drumandbytes/delistd/commit/55b1f7176fb46feea2d68b0ab634391c03ff539f))
* **brokers:** mark 82 US brokers global where their policy gives EU or UK people data rights ([2d1eef3](https://github.com/drumandbytes/delistd/commit/2d1eef33e177018f7f722470f3dda15243130497))
* **brokers:** recheck the verified list and sync it with the main list ([abf04eb](https://github.com/drumandbytes/delistd/commit/abf04eb28fb8e0e0963b45c2c95a2d8aecfda976))
* **brokers:** remove Hexasoft Development Sdn. Bhd. (IP2Location), not a data broker ([06fc160](https://github.com/drumandbytes/delistd/commit/06fc16062f4e7db977c104349b605fa12ac14c06))
* **brokers:** scope eight more brokers to the US ([88d6c67](https://github.com/drumandbytes/delistd/commit/88d6c672988d26c1482c141fed22376b7dd908c2))
* **brokers:** scope ten brokers that state they hold US or US and Canada data only ([ea03d26](https://github.com/drumandbytes/delistd/commit/ea03d264d3b0f4025b96452c093ed90477998a46))
* **brokers:** send Ekata requests to the address its current notice names ([eb066f8](https://github.com/drumandbytes/delistd/commit/eb066f8857ae56d38f2fa528d9c5c12ba65deff4))
* **brokers:** stop emailing 13 vendors that hold only device or pseudonymous data ([287112d](https://github.com/drumandbytes/delistd/commit/287112d3d25ceb50126329bc21f6f832de469921))
* **brokers:** stop emailing 16 more vendors whose policy says they hold no name or email ([53a4240](https://github.com/drumandbytes/delistd/commit/53a4240e93a58bdf053431ea7af8d16247d744c9))
* **brokers:** stop emailing 23 form-only brokers and correct 64 request addresses ([da58b35](https://github.com/drumandbytes/delistd/commit/da58b3560af92fdd306256e51de7e3aacb0be272))
* **brokers:** stop emailing ad vendors that hold only hashed or device data ([9e6289f](https://github.com/drumandbytes/delistd/commit/9e6289fa605ada3fe8fadc3c56eda82a0f2d9d73))
* **brokers:** stop emailing Cadent, which deletes only by device ([22c2282](https://github.com/drumandbytes/delistd/commit/22c228298d50d26fd0207b2549708e473eb9d4de))
* **brokers:** stop emailing companies that take requests only by form or phone ([6cebbf9](https://github.com/drumandbytes/delistd/commit/6cebbf9f4d52b72a59c331660b1ffb5861cf34e2))
* **brokers:** stop emailing IAB vendors that cannot match a name or email ([9330efd](https://github.com/drumandbytes/delistd/commit/9330efd81c0bec5272a4162389149920526ddbe6))
* **brokers:** stop the GVL importer defaulting to global and mailing device-only vendors ([b6729b1](https://github.com/drumandbytes/delistd/commit/b6729b1a245eb17b49b868f7ebebbf496934793b))
* **brokers:** tidy the IAB recheck and its weekly check ([42869e3](https://github.com/drumandbytes/delistd/commit/42869e30eae87a370a70f22d14699d7641425db8))
* **browser:** bound the wait for Chrome to attach and retry once with a fresh process ([c3a2783](https://github.com/drumandbytes/delistd/commit/c3a27835f87d6e58756e87dc409b40cd8a52ece5))
* **email:** don't resend a letter whose final SMTP reply was lost ([d41dfe5](https://github.com/drumandbytes/delistd/commit/d41dfe58a1697f46be094744cf71e38972650794)), closes [#508](https://github.com/drumandbytes/delistd/issues/508)
* **history:** resolve a relative database path before building the SQLite URI ([8f22701](https://github.com/drumandbytes/delistd/commit/8f227019df3db5e31fb91b95bbc89bfcc7eb645b))
* **i18n:** correct the still-listed UI wording after the native-style language review ([b24bd73](https://github.com/drumandbytes/delistd/commit/b24bd73467d301fcb386c03aee307c879053c6fe))
* **i18n:** use a neutral Japanese term for the shared History page strings ([ce479ad](https://github.com/drumandbytes/delistd/commit/ce479ade95efee0913e19dbd2510b47cf97c92d7))
* **i18n:** use the neutral complaint-document wording in the remaining Japanese strings ([baa41d2](https://github.com/drumandbytes/delistd/commit/baa41d295c7b68bdbeb34c61f1f36e25a2821c1d))
* **letters:** name the Japan complaint output a phone memo in the file name and CLI hint ([b95dcc9](https://github.com/drumandbytes/delistd/commit/b95dcc986edab034848709d7d64ba054acdf6fa8))
* **listed:** sanitize listing-check notes in one place ([d532212](https://github.com/drumandbytes/delistd/commit/d532212bb973444cb3f6f297ab594a1867f47aaf))
* **mcp:** advertise arrays and objects in results, not null unions ([01c9660](https://github.com/drumandbytes/delistd/commit/01c96608fb2946fbf040ec3c6d8843e2f88c262d))
* **mcp:** drop ui_task_id from tool results ([95d0297](https://github.com/drumandbytes/delistd/commit/95d02974991d08c262ad4c161d508f4c8d3e5909))
* **mcp:** give list_brokers a stable snake_case output ([163259c](https://github.com/drumandbytes/delistd/commit/163259cfe65a03112dc2d65ec22a5d645969e221))
* **mcp:** keep tool schemas plain so every client accepts them ([eb4d96d](https://github.com/drumandbytes/delistd/commit/eb4d96d47c92344e2a4dfc6fe28b9946b24f0b74))
* **mcp:** leave next_offset out on the last page of a list ([433a369](https://github.com/drumandbytes/delistd/commit/433a3692d1aaf86d538c1708cbcea35ae6f2537e))
* **mcp:** name the batch id batch_id everywhere ([c86c2d8](https://github.com/drumandbytes/delistd/commit/c86c2d8b3021e032f1bb1cda1ff6effc70e3fcdd))
* **mcp:** refuse mcp approve unless stdin is a real terminal ([667f3af](https://github.com/drumandbytes/delistd/commit/667f3afc24b4e3f55064563a6f31b2290175419d))
* **mcp:** rename send_request to send_email and give it one result shape ([7825cb8](https://github.com/drumandbytes/delistd/commit/7825cb8ac3ca6d04e96d49c70851f7605d471fee))
* **mcp:** say who the retry reason is for and drop the missing decline path ([4feeb3b](https://github.com/drumandbytes/delistd/commit/4feeb3b567455ab6e3249b976ed91298390d0ff6))
* **site:** correct the DROP deadline to 45 days in the ignored-broker guide ([52f1ed7](https://github.com/drumandbytes/delistd/commit/52f1ed761b6c1eeb95bccf5509fed68d7d2c8bdd))
* **site:** correct translations of the device-ID sentences ([2809990](https://github.com/drumandbytes/delistd/commit/2809990e4e92a5263c60a8a1b4a766f0c043b81b))
* **site:** keep the header on one line at 1280 px in every language ([a48ffc6](https://github.com/drumandbytes/delistd/commit/a48ffc64eace2ba71562a495cbd816e24363b355))
* **site:** keep the Japanese header on one line at 1024 px ([ada8298](https://github.com/drumandbytes/delistd/commit/ada82980caf8f24e10ee808c27ce6dff67ab4ce5))
* **site:** say details leave your computer only when you send them to a broker ([ae92437](https://github.com/drumandbytes/delistd/commit/ae924373518071c759cfe15294bc4b5b2b3aace3))
* **site:** stop publishing broker notes and say whose data a broker holds ([e620022](https://github.com/drumandbytes/delistd/commit/e62002278f0d12d9cccef7edcd46afcea5784021))
* **web:** compare the listing-check date in UTC, as the store keeps it ([9b48f33](https://github.com/drumandbytes/delistd/commit/9b48f330a6b7484ded8b8daad99f226d15590384))
* **web:** count the verified list without the region setting when Europe is preselected ([a3f474f](https://github.com/drumandbytes/delistd/commit/a3f474fe7f7c29e8981edf0f71e096e047abcfb8))
* **web:** keep an open Check if listed panel open when the broker list is searched or filtered ([da70d82](https://github.com/drumandbytes/delistd/commit/da70d82d0c896755ff3ecfbc1ad22cf13f686dc3))
* **web:** keep the Pipeline hover tips on screen and hide them on phones ([6694519](https://github.com/drumandbytes/delistd/commit/66945198985c5f1079f57280441a88b3a9f47ac9))
* **web:** remove the unused send-history confirm string ([7c491e5](https://github.com/drumandbytes/delistd/commit/7c491e5ee5d3808b0b3630e3853a7251a7ea0f39))
* **web:** resolve the scheduled run's binary before the goroutine ([0fca0ad](https://github.com/drumandbytes/delistd/commit/0fca0ad691e11fcc85aae0977546fdb59fef432d))
* **web:** show the still-listed check date as ISO 8601 so translated lines no longer carry an English date ([badc556](https://github.com/drumandbytes/delistd/commit/badc5562c476f49841fd6e8ae684389ffc2a6c94))
* **web:** wrap Pipeline controls and notice actions ([6e5412f](https://github.com/drumandbytes/delistd/commit/6e5412f0181d3b21a18c109906eccc4d8af8c116))
* **web:** write the other Danger Zone labels in sentence case ([b5726d1](https://github.com/drumandbytes/delistd/commit/b5726d15a10ceb8df286c0ecff85533da291705d))
* **web:** write the still-listed Danger Zone label in sentence case ([0151761](https://github.com/drumandbytes/delistd/commit/0151761b32dc2c333e851263b590286a44a94ea0))

## [3.7.0](https://github.com/drumandbytes/delistd/compare/v3.6.0...v3.7.0) (2026-12-20)


### Features

* **authorities:** add Indonesia, Taiwan and Hong Kong ([166367c](https://github.com/drumandbytes/delistd/commit/166367c626f373b2c098cd0c1b67a8b6341782b4))
* **auto:** split shared send budget across profiles ([494f055](https://github.com/drumandbytes/delistd/commit/494f0554b58d113f74b05bd6f8b8553a7dffeca8))
* **brokers:** add 12 UK B2B, people-search and credit data brokers ([e80564d](https://github.com/drumandbytes/delistd/commit/e80564df06adf69d43a2829cb3b579291007bdf5))
* **brokers:** add 12 UK consumer data and lead-generation brokers ([ff9859e](https://github.com/drumandbytes/delistd/commit/ff9859e7a16d021041223de8d06a473298dc0b61))
* **brokers:** add 22 UK data brokers to the verified list ([83ffbb2](https://github.com/drumandbytes/delistd/commit/83ffbb2d512bec069f525fc3a896617c11d403ba))
* **complaint:** warn that a KVKK complaint is only taken between day 31 and day 60 ([b6d864b](https://github.com/drumandbytes/delistd/commit/b6d864b1c9a5c8d4a15c4c0f2035d07f66085c22))
* **complaint:** warn that the Japanese PPC takes complaints by phone only ([af28417](https://github.com/drumandbytes/delistd/commit/af284171ce5b6f1446bc861e5ccdb3f4d69c646e))
* **config:** add options.english_copy to choose which translated letters carry an English copy ([c937db4](https://github.com/drumandbytes/delistd/commit/c937db4d333a1b78b7f5bf0fce5bb6ba1333bb3c))
* **config:** make options.english_copy opt-in ([1ed0adb](https://github.com/drumandbytes/delistd/commit/1ed0adbe587caeb92ba79b9d50ac22f8767b3f9d))
* **history:** record whether each request was sent with minimal details ([fe793fb](https://github.com/drumandbytes/delistd/commit/fe793fb8f42a8bfb42e36701dda1bb235371154e))
* **i18n:** add the complaint warning translations to all 34 catalogs ([b834d63](https://github.com/drumandbytes/delistd/commit/b834d6306fff8cf93bc63cb9423b14261aece30d))
* **i18n:** add the Nationality label to every catalog and refresh the page snapshot ([b2e39e3](https://github.com/drumandbytes/delistd/commit/b2e39e35cf4359cc508ef3ca97e99e4b8a01e977))
* **inbox:** attribute replies from another domain through the Message-ID they quote ([3d7b997](https://github.com/drumandbytes/delistd/commit/3d7b997dc0c7eb5e794a79573275c4ff63d74e68)), closes [#448](https://github.com/drumandbytes/delistd/issues/448)
* **inbox:** list unmatched replies and attach one to a broker by hand ([f1d619d](https://github.com/drumandbytes/delistd/commit/f1d619ddcf3362ae86313f3e6ef776bf016e29e7)), closes [#448](https://github.com/drumandbytes/delistd/issues/448)
* **inbox:** match replies from a subdomain of a broker's own domain ([23ebb09](https://github.com/drumandbytes/delistd/commit/23ebb09af158b00106e1ad4701dfe8e8e811aef9)), closes [#448](https://github.com/drumandbytes/delistd/issues/448)
* **letters:** add a Turkish KVKK follow-up letter for a broker that never replies ([6ee680e](https://github.com/drumandbytes/delistd/commit/6ee680e57a0451d83e97710a777a4bc0afa680d4))
* **letters:** add a UK GDPR letter for GB profiles and sharpen the GDPR wording ([2020bbe](https://github.com/drumandbytes/delistd/commit/2020bbe781fd7a60410480b551fcede885844270))
* **letters:** add options.minimal_details to send only name, email and country ([6d57a47](https://github.com/drumandbytes/delistd/commit/6d57a473d25d746a9706290b713fdfe1317678d1))
* **letters:** add the Hong Kong PDPO letter (direct-marketing opt-out and access request) ([6e1491b](https://github.com/drumandbytes/delistd/commit/6e1491b2d703bf0f5e5410755e5792f20ef3cf7d))
* **letters:** print the nationality in the KVKK letter and follow-up when set ([931b139](https://github.com/drumandbytes/delistd/commit/931b139469faa1fdad7851d11cc34539b0a3ef75))
* **letters:** print the Telefon line in the Malay complaint ([e36b29e](https://github.com/drumandbytes/delistd/commit/e36b29ea148f6ecb7cc40c98a4a00f08fe98a142))
* **letters:** send a follow-up letter when a broker never replies past the deadline ([dfa1917](https://github.com/drumandbytes/delistd/commit/dfa19173a22371091ff99f8861d43ef11ecc2246))
* **mcp:** thread-match in scan_inbox and add a read-only list_unmatched_replies tool ([9ad2b26](https://github.com/drumandbytes/delistd/commit/9ad2b269b652d44eabeaa863ade394fa6d39167a)), closes [#448](https://github.com/drumandbytes/delistd/issues/448)
* **profile:** add an optional national_id field printed in the KVKK letter ([467a856](https://github.com/drumandbytes/delistd/commit/467a8566f4dc017cec723f4af6f39cffdb4d465e))
* **profile:** add an optional nationality field, set by flag, config key and web form ([c25449c](https://github.com/drumandbytes/delistd/commit/c25449ce6ee2bd22c71f96dc36c9ef26bef24289))
* **send:** make the resend wait follow the reply stage ([c37f9a1](https://github.com/drumandbytes/delistd/commit/c37f9a15d6f5139c622b45cba2e40b0a9df7345e))
* **template:** append the English letter to translated removal, follow-up and complaint letters ([df6d433](https://github.com/drumandbytes/delistd/commit/df6d43379cb16e8b6e58ce7fc28313a6eff6d9e7))
* **web:** add a Settings checkbox and config key for options.followup ([74874e2](https://github.com/drumandbytes/delistd/commit/74874e2119a9bc22d3fef9a5d4dabcc459ffd84a))
* **web:** add the English copy checkboxes to Settings, with translations ([53da692](https://github.com/drumandbytes/delistd/commit/53da692b417d77034993a4e2e3bb1c567f85a7e0))
* **web:** list unmatched replies on the Pipeline page and file one under a broker ([f379aa8](https://github.com/drumandbytes/delistd/commit/f379aa848a7e268621df8fd1cd59e581fe2e1420))
* **web:** name the United Kingdom in the local-law settings and banner text ([6314d3b](https://github.com/drumandbytes/delistd/commit/6314d3b120df4a7fc459facf29338bb36e05d45c))
* **web:** note broker counts for non-US profiles under Target Regions and in list-brokers ([1a24454](https://github.com/drumandbytes/delistd/commit/1a24454016009726e3280aa3d9277c7806ae5b66))
* **web:** translate the complaint zip warnings with the request language ([d95df81](https://github.com/drumandbytes/delistd/commit/d95df81d48ad5d839b221ab32ed9fbf61f013578))


### Bug Fixes

* **authorities:** add the PCPD complaint address and email and name form OPS003 in the Hong Kong letter ([4a51faa](https://github.com/drumandbytes/delistd/commit/4a51faab083dc7993a5df859ce4aa4208a3aa6e0))
* **authorities:** correct the Indonesia, Taiwan and Hong Kong notes ([2797c4b](https://github.com/drumandbytes/delistd/commit/2797c4bf22573fe54bd6d846bd70aafd5c8cd387))
* **brokers:** add the TransUnion UK marketing route and its verified DPO address ([547a12a](https://github.com/drumandbytes/delistd/commit/547a12acbf9f5999ca47983a856ff405648daaa0))
* **brokers:** align UK broker notes with what each policy says ([29b20de](https://github.com/drumandbytes/delistd/commit/29b20deb75b571c1ed0034d120f8c350e00e6313))
* **brokers:** clarify driven-marketing-services email spellings and DPO ([cab6ee2](https://github.com/drumandbytes/delistd/commit/cab6ee2439df397ffc5e5ef2a3e85b498ac94262))
* **brokers:** confirm People Data Labs EU/UK scope from policy section 13 ([cec7b78](https://github.com/drumandbytes/delistd/commit/cec7b78edc8583325588df476659ecf3ed11a467))
* **brokers:** correct Data Locator, UKPhonebook, MyOffers and CACI notes after recheck ([0ce5f42](https://github.com/drumandbytes/delistd/commit/0ce5f42783c51fc410442cdbbb8693da2e59751a))
* **brokers:** mark 13 B2B contact databases global, not us or eu ([ae29598](https://github.com/drumandbytes/delistd/commit/ae29598b984514bf25740f052a851cb51f68f1f5))
* **brokers:** record the MyOffers policy as re-read and confirmed ([adc65fc](https://github.com/drumandbytes/delistd/commit/adc65fc657e5cf73a9cb0a7f1d2b53d9ff129312))
* **brokers:** refresh UK broker contacts from their privacy pages ([ab31a82](https://github.com/drumandbytes/delistd/commit/ab31a82a27ccf1dbcf3f1b8a943b63d6b5c4f508))
* **brokers:** reword prospecting-for-gold UK scope to what its pages say ([d0eb613](https://github.com/drumandbytes/delistd/commit/d0eb613ca69a35715162e96ee67e045670847e6c))
* **brokers:** say what a request can achieve at UK credit, fraud and ID bureaus ([eeb62fb](https://github.com/drumandbytes/delistd/commit/eeb62fbb041b53da6d9a72dcc9c484496d3722fb))
* **brokers:** scope 1st-locate-uk to GB and spell out its removal routes ([52178b9](https://github.com/drumandbytes/delistd/commit/52178b97a27df4a9ced43dd17fd96379843ea9e1))
* **brokers:** scope crediva to GB and quote its refusal notice ([d8351ec](https://github.com/drumandbytes/delistd/commit/d8351ecbd1518df97f9ebe206df65d123bbf15aa))
* **brokers:** scope Equifax marketing to the UK entity and record its objection route ([7474523](https://github.com/drumandbytes/delistd/commit/74745234228b3c07cb882d0f7c455e635b39077e))
* **brokers:** scope UK-only list sellers to GB ([a4c2523](https://github.com/drumandbytes/delistd/commit/a4c2523c55c6b57fdbe67a3814ce10b6db0fff3d))
* **brokers:** soften electric-marketing and marketscan notes to what the pages say ([1bd5223](https://github.com/drumandbytes/delistd/commit/1bd5223084528c37339e57936453337c8393cd56))
* **brokers:** source 118-data-resource address to the ICO entry ([7bf1f34](https://github.com/drumandbytes/delistd/commit/7bf1f341f0dbb3470b511c710849958534efbdb1))
* **brokers:** tag Lead411 global, separate verified claims in B2B notes ([40952f8](https://github.com/drumandbytes/delistd/commit/40952f88d456782f0a4e64c7be458dcdb283e68a))
* **brokers:** update Lead411, ProspectBase and Kaspr removal routes ([905e1f5](https://github.com/drumandbytes/delistd/commit/905e1f5618683a5eb5f98d244bb6d14b71054814))
* **complaint:** state both KVKK complaint limits in the warning ([3ece0d9](https://github.com/drumandbytes/delistd/commit/3ece0d94e8f3ed4d8d0701692252bdfe08f9cb36))
* **docs:** list all 18 local-law countries in the settings, history, getting-started, FAQ and parity text ([eb754fb](https://github.com/drumandbytes/delistd/commit/eb754fbf2aa5fbe36a910202a3df401aa2e36e72))
* **docs:** rename the UK regulator to the Information Commission (ICO) ([e6fbf25](https://github.com/drumandbytes/delistd/commit/e6fbf25425e75e51e52eedb44276a96699cb5b8b))
* **evidence:** rebuild sent letters with the full profile regardless of minimal_details ([d03e7e9](https://github.com/drumandbytes/delistd/commit/d03e7e9bcfeb1ed13df6ddc480f8b1a6b0c27726))
* **i18n:** bring the es-419 commands doc in line with the English local-law list and schedule text ([e30fb22](https://github.com/drumandbytes/delistd/commit/e30fb2202b804666313af7ee8b6c9d645577cdf4))
* **i18n:** correct the Turkish, Hungarian and Japanese follow-up and ID texts ([aa06e48](https://github.com/drumandbytes/delistd/commit/aa06e485061c2e84f8ca161e23e16857b5f52032))
* **i18n:** isolate template tokens in right-to-left pages so {{.FullName}} is not mirrored ([7860d47](https://github.com/drumandbytes/delistd/commit/7860d4719c9c6cbde6a2b690ab70677654c9e837))
* **i18n:** update the ar UI catalog, docs and site pages ([b4f71e5](https://github.com/drumandbytes/delistd/commit/b4f71e505ee94b7c1094dc1391420de66f2696cc))
* **i18n:** update the bg UI catalog, docs and site pages ([6c938cd](https://github.com/drumandbytes/delistd/commit/6c938cd1719bc54720c5f2fa3b10a16299c18a52))
* **i18n:** update the cs UI catalog, docs and site pages ([c7de43e](https://github.com/drumandbytes/delistd/commit/c7de43eb72918a7771e603fa61e60c05e5c83f6c))
* **i18n:** update the da UI catalog, docs and site pages ([c118057](https://github.com/drumandbytes/delistd/commit/c1180572a3566b56e0617fc4f60750dcbd80fd76))
* **i18n:** update the de UI catalog, docs and site pages ([cc1caf6](https://github.com/drumandbytes/delistd/commit/cc1caf620f7f43d98a085e0afc0feb0846aa52fc))
* **i18n:** update the el UI catalog, docs and site pages ([a98b91c](https://github.com/drumandbytes/delistd/commit/a98b91c3d75a606ea39a5134c528c99ef70f83a0))
* **i18n:** update the es UI catalog, docs and site pages ([cee8677](https://github.com/drumandbytes/delistd/commit/cee8677acc26aa7e46cd490d4f3d0ba81cbbfb1a))
* **i18n:** update the es-419 UI catalog, docs and site pages ([02afc72](https://github.com/drumandbytes/delistd/commit/02afc72985ebb94b9bb769eb707506101d5a08ae))
* **i18n:** update the et UI catalog, docs and site pages ([d4c3423](https://github.com/drumandbytes/delistd/commit/d4c3423e13d12246a0b3b3a57b8750903547ded7))
* **i18n:** update the fi UI catalog, docs and site pages ([9043f22](https://github.com/drumandbytes/delistd/commit/9043f227f1275f2d143bd5417bf6eb2a9628e613))
* **i18n:** update the fr UI catalog, docs and site pages ([c380596](https://github.com/drumandbytes/delistd/commit/c380596028bf0b57464902b93d3aa030b0c7edf1))
* **i18n:** update the hr UI catalog, docs and site pages ([25d8468](https://github.com/drumandbytes/delistd/commit/25d84686d980a21b0375630d01c81963b171055b))
* **i18n:** update the hu UI catalog, docs and site pages ([3943ede](https://github.com/drumandbytes/delistd/commit/3943ede10ac5f3522d4401f1cec1d9d3c45f8628))
* **i18n:** update the id UI catalog, docs and site pages ([7cf1d3e](https://github.com/drumandbytes/delistd/commit/7cf1d3ed623774077ff9027a94869e93cbda0bcb))
* **i18n:** update the is UI catalog, docs and site pages ([d6c2456](https://github.com/drumandbytes/delistd/commit/d6c245647c2afc3fd5da072e281b9a3b040b116f))
* **i18n:** update the it UI catalog, docs and site pages ([5cf3c1a](https://github.com/drumandbytes/delistd/commit/5cf3c1ae54eaeb39310e78c8c22e258842d5e452))
* **i18n:** update the ja UI catalog, docs and site pages ([4517d62](https://github.com/drumandbytes/delistd/commit/4517d6202c3b37cdeca47afcfba42d8a619822e0))
* **i18n:** update the ko UI catalog, docs and site pages ([62ed33d](https://github.com/drumandbytes/delistd/commit/62ed33d82fbac22f067b5010271957ad457ebff2))
* **i18n:** update the lt UI catalog, docs and site pages ([026daac](https://github.com/drumandbytes/delistd/commit/026daacecc0e45ae1934e8ad6f5107a20bf956f3))
* **i18n:** update the lv UI catalog, docs and site pages ([0efc787](https://github.com/drumandbytes/delistd/commit/0efc787ae068bf8bbada9a3b27d15be5e8e8895e))
* **i18n:** update the ms UI catalog, docs and site pages ([177ed69](https://github.com/drumandbytes/delistd/commit/177ed691cf640bd4586de604156bde8b848a96b0))
* **i18n:** update the nl UI catalog, docs and site pages ([1cf87f2](https://github.com/drumandbytes/delistd/commit/1cf87f256c49077c414c55b428ae0a5e4fb285f6))
* **i18n:** update the no UI catalog, docs and site pages ([1970082](https://github.com/drumandbytes/delistd/commit/19700827881b9711fdaf521826c44a42c8a5758c))
* **i18n:** update the pl UI catalog, docs and site pages ([d4cb0cb](https://github.com/drumandbytes/delistd/commit/d4cb0cb85e847567ffcf1fdefb443a5862e01fed))
* **i18n:** update the pt UI catalog, docs and site pages ([47b0eda](https://github.com/drumandbytes/delistd/commit/47b0eda0973920a4037e302094766eba995f2c23))
* **i18n:** update the pt-br UI catalog, docs and site pages ([00dd214](https://github.com/drumandbytes/delistd/commit/00dd214d7e704314792eb019a480ab7605597192))
* **i18n:** update the ro UI catalog, docs and site pages ([93ff6b8](https://github.com/drumandbytes/delistd/commit/93ff6b872382b934ad3716163b84715582e3689e))
* **i18n:** update the ru UI catalog, docs and site pages ([6cfd72b](https://github.com/drumandbytes/delistd/commit/6cfd72bdb656c7c2ba04e8f4495cbc7eae209c98))
* **i18n:** update the sk UI catalog, docs and site pages ([956872b](https://github.com/drumandbytes/delistd/commit/956872b1ff23b20f96972f6600401fd33289219f))
* **i18n:** update the sl UI catalog, docs and site pages ([3284856](https://github.com/drumandbytes/delistd/commit/328485613a08e30549e1794e1bd4a1e8ed3875ab))
* **i18n:** update the sv UI catalog, docs and site pages ([148b2e2](https://github.com/drumandbytes/delistd/commit/148b2e2d3ad502e6320ac0221133132000e58951))
* **i18n:** update the tr UI catalog, docs and site pages ([fb141c1](https://github.com/drumandbytes/delistd/commit/fb141c11467bcab9d2f6f6c23392df39ede2f25a))
* **i18n:** update the vi UI catalog, docs and site pages ([90036d8](https://github.com/drumandbytes/delistd/commit/90036d89e5e99edb82e0f4784b8c90d35614e58d))
* **i18n:** update the zh UI catalog, docs and site pages ([791d301](https://github.com/drumandbytes/delistd/commit/791d301129668bec1650df2a5e2286d28ab5d48f))
* **inbox:** report a failed archive of an attached reply and hide filed mail from the list ([84007ad](https://github.com/drumandbytes/delistd/commit/84007adeb4637472cce9da5f101e4e9bf4762448)), closes [#448](https://github.com/drumandbytes/delistd/issues/448)
* **letters:** align the GDPR and local-law letters with the statute wording in every language ([a5debc2](https://github.com/drumandbytes/delistd/commit/a5debc2525e77d05635c97098c2e685612403c6b))
* **letters:** drop the s. 35K citation and keep the s. 26 and DPP 2(2) wording apart in the Hong Kong letter ([4412b6b](https://github.com/drumandbytes/delistd/commit/4412b6bdada42f3f82e27f9569e49711d459955a))
* **letters:** frame HK s. 26 as the controller's duty, condition s. 35L and order the access request first ([f4644c6](https://github.com/drumandbytes/delistd/commit/f4644c64d7cc46fc807093b69fd719d0dafcddc7))
* **letters:** make the UK follow-up a section 164A complaint and tighten its wording ([9f0992f](https://github.com/drumandbytes/delistd/commit/9f0992f8705c571f3c4c1f8693497551ebe41bed))
* **letters:** stop sending the KVKK follow-up after day 53 of the original request ([053eb90](https://github.com/drumandbytes/delistd/commit/053eb9072fbd04514720938db646fa8ec4d0a0f0))
* **letters:** tighten the Turkish KVKK letters and print the postal address in the follow-up ([4dab130](https://github.com/drumandbytes/delistd/commit/4dab13051d61b84f0ef5689cee8fda9c5a510cbc))
* **site:** ellipsize the nav search label with the full text in its title ([7a655a4](https://github.com/drumandbytes/delistd/commit/7a655a4aea8100b44e54bdd96cf863add5ba7521))
* **site:** keep the nav search label readable by letting the nav wrap ([ecdaf9d](https://github.com/drumandbytes/delistd/commit/ecdaf9de3f741fec8433950f1f162b0d6b5d4276))
* **site:** update the /try tour strings in every language ([5507daf](https://github.com/drumandbytes/delistd/commit/5507dafa6ab2a278ebd1d3eea671397b75a716b4))
* **web:** cap form controls at their container width so a long country list cannot widen the page ([dfb1553](https://github.com/drumandbytes/delistd/commit/dfb1553f61f65d767819c601fc300dd870c849af))
* **web:** let account notes break long words instead of clipping in the card ([9e2a4c5](https://github.com/drumandbytes/delistd/commit/9e2a4c55aa450c079bdbb96cfea081a30bc099f5))
* **web:** name Hong Kong in the local-law Settings text in all languages ([af8ac4b](https://github.com/drumandbytes/delistd/commit/af8ac4bfad7c5d4162f163ee6c798e1ac7f28bef))
* **web:** name the Turkish KVKK follow-up in the follow-up Settings text, config example, README and docs in all languages ([f99b9c5](https://github.com/drumandbytes/delistd/commit/f99b9c5e44ae85535363069d7d25ab18db4fc4ab))
* **web:** say the shipped Microsoft app is publisher-verified in the sign-in note ([a5dff92](https://github.com/drumandbytes/delistd/commit/a5dff922ee99e25f00d611cf322e8a4aeb1a3095))
* **web:** wrap long button labels on narrow screens ([57b04ff](https://github.com/drumandbytes/delistd/commit/57b04ffdde7ac7a0981593e83266fb0631628680))
* **web:** wrap long stat labels on the pipeline page ([358c68d](https://github.com/drumandbytes/delistd/commit/358c68db3eeef129eb62cc24a3d61c674ee8b8d9))

## [3.6.0](https://github.com/drumandbytes/delistd/compare/v3.5.0...v3.6.0) (2026-12-12)


### Features

* **site:** add iPhone and iPad to the roadmap exploration and translate it into all 35 languages ([adc804a](https://github.com/drumandbytes/delistd/commit/adc804a6b4a8e2cf6869f47c746dd020b938986c))
* **site:** changelog page, what leaves your machine on the privacy page, release attestations ([d44209e](https://github.com/drumandbytes/delistd/commit/d44209e10396a3fc06c133241e0df6b83b8d284f))
* **site:** interactive web UI demo at /try, built from a fictional account ([b0c5c02](https://github.com/drumandbytes/delistd/commit/b0c5c02c16fc55234ceea9845fc1c1273c4d7217))
* **site:** roadmap page, linked from the footer ([dd0904c](https://github.com/drumandbytes/delistd/commit/dd0904c30c6e44c8ae026576cf484452f1b22006))
* **site:** translate the /try tour, link the demo from the nav, polish its styling ([d589941](https://github.com/drumandbytes/delistd/commit/d589941fee3679bbd425d0ca18a1834d33f225f9))


### Bug Fixes

* **site:** only follow /docs/ paths from the version picker ([1b663b9](https://github.com/drumandbytes/delistd/commit/1b663b9a72a7ec1cfd6986ec7c40faa69ebba9c8))
* **site:** resolve the version picker target as a URL and check its origin ([5a4840f](https://github.com/drumandbytes/delistd/commit/5a4840f59275d46a3e234457b8f39f9656402123))
* **site:** send a Content-Security-Policy and drop the inline onchange handler ([260ad93](https://github.com/drumandbytes/delistd/commit/260ad93ff5522be77aa3787daea46ed672ccac12))
* **site:** the analytics beacon reports to the site's own origin, so connect-src needs no extra host ([31788a3](https://github.com/drumandbytes/delistd/commit/31788a31d1355eff4a78a19ec4dedc16a85af32b))
* **web:** keep every @ readable in the mail-app link ([ff18e1d](https://github.com/drumandbytes/delistd/commit/ff18e1dc5c088edaa6290f02354f965221e6e89c))
* **web:** set the Secure cookie flag when served over TLS ([676959e](https://github.com/drumandbytes/delistd/commit/676959e69680bfa4a99859e2e594206aab1a8d9b))

## [3.5.0](https://github.com/drumandbytes/delistd/compare/v3.4.0...v3.5.0) (2026-12-10)


### Features

* **config:** per-profile advertising IDs, kept out of requests and exports ([d35f1dd](https://github.com/drumandbytes/delistd/commit/d35f1dd5b47fe25b61da57dfa76f10e0ba1d0e9a))
* **inbox:** flag replies that ask for an advertising ID ([1c37b67](https://github.com/drumandbytes/delistd/commit/1c37b673677297ab33c1b947e4b7e45e7a306238))
* **web:** answer a broker that asks for an advertising ID ([813fac1](https://github.com/drumandbytes/delistd/commit/813fac186fb96a44cf562a1603df2189ad7ad97c))


### Bug Fixes

* **web:** handle an unknown reply id in pipeline reply-adid ([cc79187](https://github.com/drumandbytes/delistd/commit/cc791870a298bc90bc11ac3aa7f4e00d813c123a))

## [3.4.0](https://github.com/drumandbytes/delistd/compare/v3.3.0...v3.4.0) (2026-12-10)


### Features

* **cli:** review replies, settle tasks and forms, delete history and send a test email from the CLI ([62b9c82](https://github.com/drumandbytes/delistd/commit/62b9c82b10152e481333fc3223cb9798a3b35f3b))
* **web:** bulk mark-sent, send preview, ignore daily limit, other-country brokers and drafts that follow the filter ([1b1a814](https://github.com/drumandbytes/delistd/commit/1b1a814b7cc1a033e1ca74fc6586a80eebbebe32))
* **web:** check/force broker updates, country picker and sources on the accounts page ([e83649f](https://github.com/drumandbytes/delistd/commit/e83649f12e8381404f95e8320ff574184ff62072))
* **web:** export date filter and complaint language and broker pick on the History page ([a7fb2b5](https://github.com/drumandbytes/delistd/commit/a7fb2b5a35401bcf0d711dd0ad331292aa1bdf3f))
* **web:** look-back days, per-item unverified bounce confirm and a note on mark-bounced ([027ee5b](https://github.com/drumandbytes/delistd/commit/027ee5b4d677b7d5d3e217819ee606a185325b12))
* **web:** open confirmation links from the UI, and translate the new parity strings into all 34 languages ([dcc7f2c](https://github.com/drumandbytes/delistd/commit/dcc7f2c18b110edb8e00b7c1834d1cbad72987cf))

## [3.3.0](https://github.com/drumandbytes/delistd/compare/v3.2.1...v3.3.0) (2026-12-10)


### Features

* **brokers:** add-broker takes flags for the six fields the web form has ([ce13ee5](https://github.com/drumandbytes/delistd/commit/ce13ee5ff91c2a1b3ad7ef4b80f64c682b3c7eac))
* **config:** add a key registry and the config list|get|set command ([c835dd1](https://github.com/drumandbytes/delistd/commit/c835dd13fce76c555cfd8697cbc5e976fea83151))
* **config:** config add|rm for list settings and config secret for mail passwords ([6d0afa3](https://github.com/drumandbytes/delistd/commit/6d0afa323b399b67db378943552284d16c5fd61f))
* **config:** profile edit takes flags for date of birth and the other-names, emails, addresses and phones ([12d56a3](https://github.com/drumandbytes/delistd/commit/12d56a319818e9a2cf69d2fd2ff17ee2d2e8d8d0))
* **i18n:** translate the new Settings strings into all 34 languages ([394244c](https://github.com/drumandbytes/delistd/commit/394244c9bd6f17a19e3515ef7cfcb0543c1f9055))
* **profile:** a flag for every field, and for the profile's own mail account ([5fbbd32](https://github.com/drumandbytes/delistd/commit/5fbbd32ae15af5f4b07640ddf9df518ed7bd2bf1))
* **schedule:** the time between automatic cycles is a setting, in the CLI and the Automation card ([a0fcbf4](https://github.com/drumandbytes/delistd/commit/a0fcbf4c548195760ee03d0bfb44d04b6e41df1b))
* **site:** filter the opt-out guides list by the same region as the directory ([8992197](https://github.com/drumandbytes/delistd/commit/8992197b7fd2ab8a6261d0d489fdd6092a5a3a09))
* **site:** offer pan-EU and global guides in the 11 non-EU languages, render every language from one template ([660e24c](https://github.com/drumandbytes/delistd/commit/660e24c7ed27d7a00dffa6701fa277049b0d5d10))
* **site:** one-row nav with a More menu, a link-list language picker, and the broker sheet on translated home pages ([186901f](https://github.com/drumandbytes/delistd/commit/186901f87ffae1e2c3ef07361f54df31a79e5f7d))
* **site:** open the broker directory on EU and global brokers from EU-language pages ([c205b2d](https://github.com/drumandbytes/delistd/commit/c205b2daff2c2e0d22af212b581266f0ac1a3d72))
* **site:** translate broker category labels in the directory table and filter ([0d82a64](https://github.com/drumandbytes/delistd/commit/0d82a6458ae6e6fdbb365be958f7e8ec8e471b10))
* **site:** translate the broker directory page into all 34 languages ([a236933](https://github.com/drumandbytes/delistd/commit/a23693328f3d03a0f23a17594bc337cc802b14d2))
* **site:** translate the opt-out guides for the languages each broker applies to ([3d8bd0d](https://github.com/drumandbytes/delistd/commit/3d8bd0d7c48a1b25d22e1aa66d0dd12b808466ba))
* **site:** warn on every translated guide that it is AI-drafted and not legal advice ([2af2eae](https://github.com/drumandbytes/delistd/commit/2af2eae0e12b95d7acdc0797b22b3c37c45d59a1))
* **web:** edit dry run, broker file, excluded brokers, browser and TLS settings ([9473fe8](https://github.com/drumandbytes/delistd/commit/9473fe8f29b2105a5cb81cbb749cd0e13bc16d45))
* **web:** edit the inbox folder and archive settings in Settings ([cad3168](https://github.com/drumandbytes/delistd/commit/cad3168b2910080822f35aad6817f45855fd5548))


### Bug Fixes

* **config:** register the 3.2 settings and stop the inbox form dropping them ([a377fad](https://github.com/drumandbytes/delistd/commit/a377fadcf654600d1fd22c6eec2e3e74466cdac7))
* **i18n:** formal register for the settings strings added in the config parity work ([33d7d4a](https://github.com/drumandbytes/delistd/commit/33d7d4a001045c5301a482e3f87f9a6489cd7fcf))
* **i18n:** use the formal register in the web UI text for Italian, Polish, Estonian, German, Spanish, Dutch and Romanian ([5f06ef6](https://github.com/drumandbytes/delistd/commit/5f06ef69ced26878cd3a3e74206adc533140fbf8))
* **profile:** keep a custom provider's inbox on a partial mail edit ([0af43b4](https://github.com/drumandbytes/delistd/commit/0af43b4111fc4f9353388ec1a515166d113e62f5))
* **site:** pre-ship fixes for translated guides ([f29178c](https://github.com/drumandbytes/delistd/commit/f29178c1400d1fd78ee3a5e5e693d2f1ce9a4470))
* **site:** use the formal register in the guide and directory text ([a36eb5c](https://github.com/drumandbytes/delistd/commit/a36eb5cc9a2076d7782b651fa4af2b55f0abd0cb))
* **site:** use the formal register on the Polish, Chinese, Bulgarian and Romanian pages ([ca96db8](https://github.com/drumandbytes/delistd/commit/ca96db87b0773953be57e90b19f4a750fb4ee790))

## [3.2.1](https://github.com/drumandbytes/delistd/compare/v3.2.0...v3.2.1) (2026-12-09)


### Bug Fixes

* **browser:** fill textareas and submit typeless buttons, bump chromedp to 0.24.7 ([f19b2ff](https://github.com/drumandbytes/delistd/commit/f19b2ff10f9d7c026370577e109477066445ed3d))
* **inbox:** return not-connected instead of dereferencing a nil client when tidying account replies ([c0b8531](https://github.com/drumandbytes/delistd/commit/c0b853149132b293a80a1010b53544311413ea26))
* **mcp:** treat 'has not been received' as a failed submission, not a receipt ([6620335](https://github.com/drumandbytes/delistd/commit/6620335ed0817d57fe7809954d4718f93ee14b09))

## [3.2.0](https://github.com/drumandbytes/delistd/compare/v3.1.0...v3.2.0) (2026-12-08)


### Features

* **brokers:** add Lead Lists and MyOffers, refresh compare counts ([#380](https://github.com/drumandbytes/delistd/issues/380)) ([b52890e](https://github.com/drumandbytes/delistd/commit/b52890e7317b4ae6d5216c44c7b58032b6590fa9))
* **history:** store account marks, logins, emailed requests and replies ([1b3da6d](https://github.com/drumandbytes/delistd/commit/1b3da6d0a5fc4f464b545b324fc3510078736bb2))
* **i18n:** localized GDPR letters, complaint letters and reply classification ([5be3575](https://github.com/drumandbytes/delistd/commit/5be35751ac46680a6a4079e5145efaeb67d073d6))
* **i18n:** translate the account checklist UI (72 strings) into every catalog ([07e3ae4](https://github.com/drumandbytes/delistd/commit/07e3ae4a92a4e9158bbb0dad64295cb3f90c5044))
* **i18n:** translate the reply-type placeholder into every catalog ([71d3740](https://github.com/drumandbytes/delistd/commit/71d374072d0b56df54a29d845bfb40f88a3a0bad))
* **i18n:** translate the set-reply-type strings into every catalog ([245cdbd](https://github.com/drumandbytes/delistd/commit/245cdbd789283b04e28cdb1b5a82a5cf04260410))
* **i18n:** translate the web UI into 24 languages plus Russian ([95b440a](https://github.com/drumandbytes/delistd/commit/95b440a43446d0a918f11c4fda0c1aeadcf3c367))
* **inbox:** send account deletion emails and match their replies ([0e600bd](https://github.com/drumandbytes/delistd/commit/0e600bdd70fd39e298974c1864b7375667773c1e))
* **site:** publish the account checklist page, in the nav of every language ([14724e8](https://github.com/drumandbytes/delistd/commit/14724e82e58d4393010ad9818ead4b31fa00f558))
* **site:** translated site pages and docs in 34 languages ([d537af3](https://github.com/drumandbytes/delistd/commit/d537af3e7c9c75cbff3d54f5b96243825f840416))
* **social:** an account deletion checklist with country scoping and verified email routes ([ce0e9a9](https://github.com/drumandbytes/delistd/commit/ce0e9a95ee7dbd73490a99e64efd15882a1412be))
* **template:** add Colorado Privacy Act (CPA) template and regulator support ([95ddb80](https://github.com/drumandbytes/delistd/commit/95ddb80fc8d71042a3620d917220551671c3b15d))
* **web:** Accounts tab, marks, settings and the optional deletion email composer ([20dbd0e](https://github.com/drumandbytes/delistd/commit/20dbd0e440cd570215959c8eefc81e1657250c18))
* **web:** set a reply's type by hand from the review page ([#392](https://github.com/drumandbytes/delistd/issues/392)) ([4f9a532](https://github.com/drumandbytes/delistd/commit/4f9a532b74a9d96051da5798f0abed2ce05e7c25))


### Bug Fixes

* **accountmail:** hold the cooldown across failed retries and serialize sends ([2f8b19f](https://github.com/drumandbytes/delistd/commit/2f8b19fac4935af0c3e94c58dfe5c37fa22569dc))
* **audit:** make two tests independent of fsync speed and the local time zone ([085304b](https://github.com/drumandbytes/delistd/commit/085304b356e356137d07c0dc95dbb5268ff335f8))
* **audit:** second pre-ship pass over the new code ([a79ec2f](https://github.com/drumandbytes/delistd/commit/a79ec2ff7b725fcc75835169b14fc28c9e2419ed))
* **audit:** whole-codebase pre-ship pass ([bbb229f](https://github.com/drumandbytes/delistd/commit/bbb229f2c43d440c30ba25721a189a35138d0ff1))
* **brokers:** drop Drobu Media and United One Resources, send Connection Holdings to its form ([486cce6](https://github.com/drumandbytes/delistd/commit/486cce689c486391f1056f94e9f9e2cc51d007df))
* **brokers:** remove Advantage Sales & Marketing, whose Take 5 business shut down ([f39a8ed](https://github.com/drumandbytes/delistd/commit/f39a8ede65e9580c9354becd21b08c50bffacac1))
* **brokers:** replace named-person addresses with published ones, drop five closed brokers ([e145432](https://github.com/drumandbytes/delistd/commit/e145432a320c024084b229c78df003f118219440))
* **brokers:** route Selectabase to its web opt-out form ([2ab409d](https://github.com/drumandbytes/delistd/commit/2ab409dc043626971584357da6f3c7fbf888baa4))
* **brokers:** scope Optimal Kommunikation to Sweden ([cec27bf](https://github.com/drumandbytes/delistd/commit/cec27bf33d01daa17654fa6a76000012dd25c30a))
* **brokers:** scope single-country brokers to their country ([97f9ebc](https://github.com/drumandbytes/delistd/commit/97f9ebc764abee17a2ff55457cbc7b15bd941993))
* **brokers:** use 4LegalLeads' published privacy address ([c3ad87d](https://github.com/drumandbytes/delistd/commit/c3ad87d5c0bc9c016c0f68c8e41c713a2e83b2a8))
* **brokers:** use Advantage Credit's compliance address ([016a836](https://github.com/drumandbytes/delistd/commit/016a836de0ea46a38572566c4a05635b28af13f8))
* **brokers:** use Bookyourdata's published privacy address and opt-out page ([f505785](https://github.com/drumandbytes/delistd/commit/f505785d360bcab09cd43e9e05e44da5f9b216dc))
* **brokers:** use CTAM's compliance address for SmartMove requests ([97af6f2](https://github.com/drumandbytes/delistd/commit/97af6f2e5409c41b2a02bbeea8119450b432b528))
* **brokers:** use Open Dealer Exchange's own privacy contact ([c7eb7e0](https://github.com/drumandbytes/delistd/commit/c7eb7e0fe4bfcecff599ca6ff9eb05cf5d0b29fb))
* **browser:** type with our own SendKeys to dodge a data race inside chromedp ([76264e0](https://github.com/drumandbytes/delistd/commit/76264e076ddc1ee1a473b090f8d048231d167d55))
* **deps:** bump chromedp to v0.24.3 ([#382](https://github.com/drumandbytes/delistd/issues/382)) ([c6f49dc](https://github.com/drumandbytes/delistd/commit/c6f49dc22d1d1ee13cafb3fcf77403efc1b1f0bc)), closes [#315](https://github.com/drumandbytes/delistd/issues/315)
* **i18n:** correct wording found by back-translating the new strings ([11519c2](https://github.com/drumandbytes/delistd/commit/11519c2be61b040f2e0b76fd2e1e5821312210b3))
* **i18n:** use local GDPR terms and consistent register and bounce wording ([73bbf39](https://github.com/drumandbytes/delistd/commit/73bbf397b5f4715c16ba9e19e3099442dc682d38))
* **inbox:** drop the unsourced Fastmail authserv-id ([81016fe](https://github.com/drumandbytes/delistd/commit/81016fe61ef8d7a8497984710dbd0d0fb074dbcf))
* **inbox:** stop guessing account reply matches ([4f0f10c](https://github.com/drumandbytes/delistd/commit/4f0f10c67babdb03dc0d6db0df7c35b2c000b97d))
* **inbox:** trust only Authentication-Results ids with a public source ([8e4bfde](https://github.com/drumandbytes/delistd/commit/8e4bfdeaa1ce9a39b0871af8e3ae6547704347f7))
* **mcp:** drop a redundant embedded field selector flagged by staticcheck ([f0bcc82](https://github.com/drumandbytes/delistd/commit/f0bcc829a2d3e3a1ed56fe006f3b072cbb4eb659))
* **social:** confirm five email routes and drop Lemon8's ([be5dd11](https://github.com/drumandbytes/delistd/commit/be5dd11c5a534fe037a3ec0eac024dbd52e30770))
* **template:** align the CPA letter and evidence wording with C.R.S. 6-1-1306 ([7842566](https://github.com/drumandbytes/delistd/commit/7842566d4ed845c9137aec4264d8e19d57a03188))
* **template:** cite Rule 4.06(D)(i) for the suppression record ([84e44a6](https://github.com/drumandbytes/delistd/commit/84e44a68c2db48989a60983affa544add1e4de3d))
* **template:** cite the CPA rules for suppression, processors, authentication and withheld data ([af40481](https://github.com/drumandbytes/delistd/commit/af40481214ebcce0e0e1f8b61db89d5cdabaf6ae))
* **template:** tighten the CPA letter after legal review ([f7db798](https://github.com/drumandbytes/delistd/commit/f7db798c3a39fb1d256862f5e71db40417c2a330))
* **web:** give the language selector its own surface so it passes contrast in dark mode ([9e3278d](https://github.com/drumandbytes/delistd/commit/9e3278d8d9c373b41c972ffd29bfa191549dafd5))
* **web:** require a reply type, and keep an older reply from moving the stage back ([cf6f35c](https://github.com/drumandbytes/delistd/commit/cf6f35cb571857f231023cf31c1d68479209b4f3))
* **web:** show a failed account email as failed on the composer ([4679816](https://github.com/drumandbytes/delistd/commit/467981687d285fe4461324ffd6cfb064fc0c3c8f))
* **web:** wrap the category chips on the Accounts page instead of widening it ([c576743](https://github.com/drumandbytes/delistd/commit/c5767434a276f289fed4d1ded08e07d019dae025))


### Performance Improvements

* **inbox:** fetch the mailbox once per scan for broker and account replies ([89bb2d4](https://github.com/drumandbytes/delistd/commit/89bb2d4d3c730d6f9e329d01c5e4b44368b1801f))

## [3.1.0](https://github.com/drumandbytes/delistd/compare/v3.0.6...v3.1.0) (2026-12-03)


### Features

* **brokers:** add 91 brokers, fix dead entries, sharper README and homepage ([#376](https://github.com/drumandbytes/delistd/issues/376)) ([42da5ad](https://github.com/drumandbytes/delistd/commit/42da5adb1836a00145789d671ee4e3442f88e496))

## [3.0.6](https://github.com/drumandbytes/delistd/compare/v3.0.5...v3.0.6) (2026-12-02)


### Bug Fixes

* **brokers:** scope 35 national credit bureaus and directories to their country ([#373](https://github.com/drumandbytes/delistd/issues/373)) ([fe1727b](https://github.com/drumandbytes/delistd/commit/fe1727bffdc8e2485476edd4dacc6ef5e5d059dc))
* cross-process config lock; tell same-subject replies apart ([#374](https://github.com/drumandbytes/delistd/issues/374)) ([985c96a](https://github.com/drumandbytes/delistd/commit/985c96a4644e8b9f06584f87c7f1a24c0ab97563))

## [3.0.5](https://github.com/drumandbytes/delistd/compare/v3.0.4...v3.0.5) (2026-12-02)


### Bug Fixes

* stop cleanup-bounces pinning broker entries; accept JS dialogs ([#368](https://github.com/drumandbytes/delistd/issues/368)) ([161fae0](https://github.com/drumandbytes/delistd/commit/161fae043abd2af7ecb5947879d0833bbf047c49))

## [3.0.4](https://github.com/drumandbytes/delistd/compare/v3.0.3...v3.0.4) (2026-12-02)


### Bug Fixes

* inbox and history findings from the repo audit ([#363](https://github.com/drumandbytes/delistd/issues/363)) ([175ef11](https://github.com/drumandbytes/delistd/commit/175ef1154ec668f68e7eec062d9acd4f82432c63))

## [3.0.3](https://github.com/drumandbytes/delistd/compare/v3.0.2...v3.0.3) (2026-12-02)


### Bug Fixes

* init, site, broker email and export findings from the repo audit ([#367](https://github.com/drumandbytes/delistd/issues/367)) ([1175330](https://github.com/drumandbytes/delistd/commit/11753307c71641f10b11f4a98c4c2fc75cf87115))
* security findings from the repo audit ([#366](https://github.com/drumandbytes/delistd/issues/366)) ([e7dc961](https://github.com/drumandbytes/delistd/commit/e7dc96108789b21b56e99e6637d5458df18ea58e))

## [3.0.2](https://github.com/drumandbytes/delistd/compare/v3.0.1...v3.0.2) (2026-12-02)


### Bug Fixes

* **brokers:** scope Swiss credit bureaus to Swiss residents ([#360](https://github.com/drumandbytes/delistd/issues/360)) ([aad7226](https://github.com/drumandbytes/delistd/commit/aad7226f98d0633c1b308ad4254877a6c75b1b1a))

## [3.0.1](https://github.com/drumandbytes/delistd/compare/v3.0.0...v3.0.1) (2026-11-30)


### Bug Fixes

* **brokers:** RealSource uses its privacy address and holds US records only ([#352](https://github.com/drumandbytes/delistd/issues/352)) ([c51d0d9](https://github.com/drumandbytes/delistd/commit/c51d0d9d4063d67c05d2ca3341372a0fb8647eef))

## [3.0.0](https://github.com/drumandbytes/delistd/compare/v2.7.9...v3.0.0) (2026-11-29)


### Features

* 3.0, drop the Eraser names and rewrite the inherited code ([#307](https://github.com/drumandbytes/delistd/issues/307)) ([3d64d38](https://github.com/drumandbytes/delistd/commit/3d64d3859f53bf7d9f053eb0036b8776a8593c7f))

## [2.7.9](https://github.com/drumandbytes/delistd/compare/v2.7.8...v2.7.9) (2026-11-28)


### Bug Fixes

* **brokers:** record bounced contacts from [#340](https://github.com/drumandbytes/delistd/issues/340) ([#344](https://github.com/drumandbytes/delistd/issues/344)) ([ba67447](https://github.com/drumandbytes/delistd/commit/ba6744777349572361ab1e1486777b4ec92525f5))

## [2.7.8](https://github.com/drumandbytes/delistd/compare/v2.7.7...v2.7.8) (2026-11-28)


### Bug Fixes

* **brokers:** update broken privacy contacts and opt-out instructions ([#341](https://github.com/drumandbytes/delistd/issues/341)) ([7e03690](https://github.com/drumandbytes/delistd/commit/7e0369094fa0529dbef0f19d36086e17a79f0d04))

## [2.7.7](https://github.com/drumandbytes/delistd/compare/v2.7.6...v2.7.7) (2026-11-28)


### Bug Fixes

* **deps:** bump gobwas/ws to 1.5.0 for GO-2026-6940 ([#342](https://github.com/drumandbytes/delistd/issues/342)) ([672c035](https://github.com/drumandbytes/delistd/commit/672c0355edec82e8574588be7442f90b57d4a52d))

## [2.7.6](https://github.com/drumandbytes/delistd/compare/v2.7.5...v2.7.6) (2026-11-21)


### Bug Fixes

* **site:** plain Article for the docs and guides too ([#334](https://github.com/drumandbytes/delistd/issues/334)) ([e87305e](https://github.com/drumandbytes/delistd/commit/e87305e8a0d89e06af901126f3a1756913308be9))

## [2.7.5](https://github.com/drumandbytes/delistd/compare/v2.7.4...v2.7.5) (2026-11-21)


### Bug Fixes

* **site:** use plain Article for the broker guides ([#332](https://github.com/drumandbytes/delistd/issues/332)) ([e7ee66e](https://github.com/drumandbytes/delistd/commit/e7ee66e9ed6a819515d1e49cd4818a2865f4f5a9))

## [2.7.4](https://github.com/drumandbytes/delistd/compare/v2.7.3...v2.7.4) (2026-11-21)


### Bug Fixes

* **site:** Article JSON-LD on broker guides and the comparison page ([#330](https://github.com/drumandbytes/delistd/issues/330)) ([bbbe2e9](https://github.com/drumandbytes/delistd/commit/bbbe2e9ad2c7d807ca457ecda16ec78ba4292053))

## [2.7.3](https://github.com/drumandbytes/delistd/compare/v2.7.2...v2.7.3) (2026-11-21)


### Bug Fixes

* **site:** mark guides and docs as og:type website, not article ([#328](https://github.com/drumandbytes/delistd/issues/328)) ([e773afa](https://github.com/drumandbytes/delistd/commit/e773afa75c26ba263e94512e5b0dc7ced608c319))

## [2.7.2](https://github.com/drumandbytes/delistd/compare/v2.7.1...v2.7.2) (2026-11-20)


### Bug Fixes

* **browser:** give Chrome 60s to accept the DevTools connection, not chromedp's 10s ([#326](https://github.com/drumandbytes/delistd/issues/326)) ([0c1e9c2](https://github.com/drumandbytes/delistd/commit/0c1e9c207307b843ce8f437ddfb0bab9830c29fb))

## [2.7.1](https://github.com/drumandbytes/delistd/compare/v2.7.0...v2.7.1) (2026-11-20)


### Bug Fixes

* **brokers:** update the Grata privacy email ([#319](https://github.com/drumandbytes/delistd/issues/319)); docs(oauth): app is publisher-verified ([#324](https://github.com/drumandbytes/delistd/issues/324)) ([1e5e4c6](https://github.com/drumandbytes/delistd/commit/1e5e4c64a6bf23a3f587f497f1f1b3d86c9c24f8))

## [2.7.0](https://github.com/drumandbytes/delistd/compare/v2.6.1...v2.7.0) (2026-11-16)


### Features

* **web:** phone layout trial ([#308](https://github.com/drumandbytes/delistd/issues/308)) ([5a23959](https://github.com/drumandbytes/delistd/commit/5a23959309d047bac2e02f9db6beaef8d9afd645))


### Bug Fixes

* **inbox:** decode ISO-8859-x and windows-125x mail ([#311](https://github.com/drumandbytes/delistd/issues/311)) ([ccdddaf](https://github.com/drumandbytes/delistd/commit/ccdddafe00f55d8b05a13dd58f49129d70f538ac))
* **web:** size the loading spinner itself so it renders inside a plain wrapper span ([#313](https://github.com/drumandbytes/delistd/issues/313)) ([#314](https://github.com/drumandbytes/delistd/issues/314)) ([6062731](https://github.com/drumandbytes/delistd/commit/6062731f5a3a358713d3661ed7543edfbdc34d2d))

## [2.6.1](https://github.com/drumandbytes/delistd/compare/v2.6.0...v2.6.1) (2026-11-15)


### Bug Fixes

* **site:** the homepage comparison reads on a phone, Compare joins the main menu ([#306](https://github.com/drumandbytes/delistd/issues/306)) ([6a132a7](https://github.com/drumandbytes/delistd/commit/6a132a783f9779464f9b616780a35d3474c4bb28))

## [2.6.0](https://github.com/drumandbytes/delistd/compare/v2.5.1...v2.6.0) (2026-11-15)


### Features

* **oauth:** ship the shared Microsoft app client ID as the default ([#301](https://github.com/drumandbytes/delistd/issues/301)) ([11409bd](https://github.com/drumandbytes/delistd/commit/11409bd61e0d61039925a190b8253789723720e1))
* **site:** redesign the site as a printed reference register ([#302](https://github.com/drumandbytes/delistd/issues/302)) ([1f8ba21](https://github.com/drumandbytes/delistd/commit/1f8ba21f9585b3bdc7ff0b9da230965d55536e04))
* **web:** redesign the web UI in a warmer, friendlier system ([#304](https://github.com/drumandbytes/delistd/issues/304)) ([03870e7](https://github.com/drumandbytes/delistd/commit/03870e7c2ee98dde01d055f8eb49c136e6065a7c))


### Bug Fixes

* **site:** compare page and long reading pages get real layouts ([#305](https://github.com/drumandbytes/delistd/issues/305)) ([6ff7d6d](https://github.com/drumandbytes/delistd/commit/6ff7d6db35eb4fffe5c91e1eee4eb8f350141c42))

## [2.5.1](https://github.com/drumandbytes/delistd/compare/v2.5.0...v2.5.1) (2026-11-14)


### Bug Fixes

* **site:** only guides and docs are articles, fuller Organization schema, shorter compare description ([#299](https://github.com/drumandbytes/delistd/issues/299)) ([efb5e7f](https://github.com/drumandbytes/delistd/commit/efb5e7f49b7281d1b54a9d37e503fc794f00ed63))

## [2.5.0](https://github.com/drumandbytes/delistd/compare/v2.4.1...v2.5.0) (2026-11-14)


### Features

* **site:** host the Microsoft publisher-domain association file ([#296](https://github.com/drumandbytes/delistd/issues/296)) ([5465ea5](https://github.com/drumandbytes/delistd/commit/5465ea5e1da7f05c8afabf1e5cb6695afec8232c))

## [2.4.1](https://github.com/drumandbytes/delistd/compare/v2.4.0...v2.4.1) (2026-11-14)


### Bug Fixes

* **web:** catch impossible dates of birth and validate the other profile fields ([#295](https://github.com/drumandbytes/delistd/issues/295)) ([5547eab](https://github.com/drumandbytes/delistd/commit/5547eabbf7a6ac4dd313ba48bab83548a0f6a0b4))

## [2.4.0](https://github.com/drumandbytes/delistd/compare/v2.3.4...v2.4.0) (2026-11-14)


### Features

* **schedule:** move an installed OS schedule from the eraser alias to delistd ([#290](https://github.com/drumandbytes/delistd/issues/290)) ([1ba8001](https://github.com/drumandbytes/delistd/commit/1ba8001d204299cb811ca65427e01cd599e107f9))
* **site:** add a comparison page with Incogni and DeleteMe at /compare/ ([#279](https://github.com/drumandbytes/delistd/issues/279)) ([3bcb1f4](https://github.com/drumandbytes/delistd/commit/3bcb1f46e2c32715e78ea82f280b7787d099c37f))


### Bug Fixes

* **browser:** give Chrome more time to start and the CI Chrome tests more time per step ([#292](https://github.com/drumandbytes/delistd/issues/292)) ([be24292](https://github.com/drumandbytes/delistd/commit/be242920fd5238bde910ab0b696b72cecdb0a31c))
* **docker:** set DELISTD_ALLOWED_HOSTS=* default and test both off/on in CI ([#288](https://github.com/drumandbytes/delistd/issues/288)) ([06a61e2](https://github.com/drumandbytes/delistd/commit/06a61e23ec6253cc49fdc576714a200b595ae6ae))
* **docker:** the image accepts private IPs and local names by default ([#291](https://github.com/drumandbytes/delistd/issues/291)) ([38c46ad](https://github.com/drumandbytes/delistd/commit/38c46ad3650584ba7d5694cc49dcce61d23fa476))
* **web:** support non-loopback Host headers via DELISTD_ALLOWED_HOSTS and --allowed-hosts ([#287](https://github.com/drumandbytes/delistd/issues/287)) ([e0af878](https://github.com/drumandbytes/delistd/commit/e0af87898cca76f2e9dbb2235cc67be4c78e34ce))

## [2.3.4](https://github.com/drumandbytes/delistd/compare/v2.3.3...v2.3.4) (2026-11-10)


### Bug Fixes

* **site:** docs links to upgrading-to-2.0.md no longer 404 ([#280](https://github.com/drumandbytes/delistd/issues/280)) ([5a983ad](https://github.com/drumandbytes/delistd/commit/5a983ad8c1dba146063cf40eff1469ac48301f0e))

## [2.3.3](https://github.com/drumandbytes/delistd/compare/v2.3.2...v2.3.3) (2026-11-10)


### Bug Fixes

* **web:** hide the Sending pill when no job is running ([#276](https://github.com/drumandbytes/delistd/issues/276)) ([f8cb64c](https://github.com/drumandbytes/delistd/commit/f8cb64c776a70039e78ef57d176a072788cbebb7))

## [2.3.2](https://github.com/drumandbytes/delistd/compare/v2.3.1...v2.3.2) (2026-11-10)


### Bug Fixes

* **site:** share image says Delistd ([#272](https://github.com/drumandbytes/delistd/issues/272)) ([3e56f2b](https://github.com/drumandbytes/delistd/commit/3e56f2bce44ecaacc7fc07046ef74681d28f63bd))

## [2.3.1](https://github.com/drumandbytes/delistd/compare/v2.3.0...v2.3.1) (2026-11-10)


### Bug Fixes

* **release:** allow archives with different binary counts ([#271](https://github.com/drumandbytes/delistd/issues/271)) ([dd1ab42](https://github.com/drumandbytes/delistd/commit/dd1ab425f05e8b03a4fa40dcdc6ed270c9a4ca93))

## [2.3.0](https://github.com/drumandbytes/delistd/compare/v2.2.1...v2.3.0) (2026-11-10)


### Features

* **rename:** rename Eraser to Delistd, keeping every old name working ([#269](https://github.com/drumandbytes/delistd/issues/269)) ([1690cba](https://github.com/drumandbytes/delistd/commit/1690cba8b7595dd61fbd177522a74e98f9fa8a1b))

## [2.2.1](https://github.com/drumandbytes/eraser/compare/v2.2.0...v2.2.1) (2026-11-09)


### Performance Improvements

* **docker:** cross-compile the binary instead of emulating arm64 ([#266](https://github.com/drumandbytes/eraser/issues/266)) ([d33b0b6](https://github.com/drumandbytes/eraser/commit/d33b0b682468832d25e7d6bdd2ea603b419c78b3))

## [2.2.0](https://github.com/drumandbytes/eraser/compare/v2.1.0...v2.2.0) (2026-11-09)


### Features

* **docker:** add a Docker image with headless Chromium ([#262](https://github.com/drumandbytes/eraser/issues/262)) ([a2d061a](https://github.com/drumandbytes/eraser/commit/a2d061acb14c5aa3b3364befa83953d53dafb20e)), closes [#261](https://github.com/drumandbytes/eraser/issues/261)
* **docker:** publish the image to ghcr.io on release ([#263](https://github.com/drumandbytes/eraser/issues/263)) ([5d393cc](https://github.com/drumandbytes/eraser/commit/5d393ccf8558d4e37b3b95b03350af904086ecbe))

## [2.1.0](https://github.com/drumandbytes/eraser/compare/v2.0.1...v2.1.0) (2026-11-07)


### Features

* **web:** start the UI on double-click and add a beginner setup guide ([#259](https://github.com/drumandbytes/eraser/issues/259)) ([4d6e15f](https://github.com/drumandbytes/eraser/commit/4d6e15f1b30041e50e579cc8d1827605a1a24be9))

## [2.0.1](https://github.com/drumandbytes/eraser/compare/v2.0.0...v2.0.1) (2026-11-06)


### Bug Fixes

* **brokers:** update Acxiom contact email ([#256](https://github.com/drumandbytes/eraser/issues/256)) ([1836709](https://github.com/drumandbytes/eraser/commit/1836709e516f90728ca059755b8ee1c3ce97b5ae))

## [2.0.0](https://github.com/drumandbytes/eraser/compare/v1.8.0...v2.0.0) (2026-10-31)


### ⚠ BREAKING CHANGES

* drop the legacy top-level profile: block and email.provider
* remove the deprecated monitor --once flag
* encrypt mail passwords at rest, with an optional passphrase (eraser passphrase set|clear)
* store the profile country as an ISO 3166-1 code (existing configs are migrated on first load; the original is kept as config.yaml.1x.bak)

### Features

* **brokers:** country-scoped brokers via an optional countries list in brokers.yaml, applied across send, draft, mark-sent, the web UI and MCP ([c7dad85](https://github.com/drumandbytes/eraser/commit/c7dad8545d19391df07b2c33018c671ee74b0784))
* **cli:** monitor --reclassify, list-brokers --all-countries, first-run 2.0 notice ([c7dad85](https://github.com/drumandbytes/eraser/commit/c7dad8545d19391df07b2c33018c671ee74b0784))
* drop the legacy top-level profile: block and email.provider ([c7dad85](https://github.com/drumandbytes/eraser/commit/c7dad8545d19391df07b2c33018c671ee74b0784))
* encrypt mail passwords at rest, with an optional passphrase (eraser passphrase set|clear) ([c7dad85](https://github.com/drumandbytes/eraser/commit/c7dad8545d19391df07b2c33018c671ee74b0784))
* remove the deprecated monitor --once flag ([c7dad85](https://github.com/drumandbytes/eraser/commit/c7dad8545d19391df07b2c33018c671ee74b0784))
* store the profile country as an ISO 3166-1 code (existing configs are migrated on first load; the original is kept as config.yaml.1x.bak) ([c7dad85](https://github.com/drumandbytes/eraser/commit/c7dad8545d19391df07b2c33018c671ee74b0784))
* **web:** passphrase settings and unlock page, live reload of config.yaml, check and clear bounced broker addresses, download all drafts as a zip, one-time What's new and upgrade notices ([c7dad85](https://github.com/drumandbytes/eraser/commit/c7dad8545d19391df07b2c33018c671ee74b0784))


### Bug Fixes

* eraser auto (not "auto loop") in messages and docs; release builds use Go 1.26.9 ([c7dad85](https://github.com/drumandbytes/eraser/commit/c7dad8545d19391df07b2c33018c671ee74b0784))

## [1.8.0](https://github.com/drumandbytes/eraser/compare/v1.7.1...v1.8.0) (2026-10-31)


### Features

* **brokers:** optional per-broker countries scope ([#229](https://github.com/drumandbytes/eraser/issues/229)) ([abaa46e](https://github.com/drumandbytes/eraser/commit/abaa46ef853c1bc1f685a7c4840aac904151b807))
* **brokers:** show country scope in list-brokers and web, scope single-country brokers ([#234](https://github.com/drumandbytes/eraser/issues/234)) ([f994465](https://github.com/drumandbytes/eraser/commit/f994465b6831d8007ef9becdb34be55403b671c8))

## [1.7.1](https://github.com/drumandbytes/eraser/compare/v1.7.0...v1.7.1) (2026-10-30)


### Bug Fixes

* **brokers:** remove AZ Direct at their request (German-only address data) ([#227](https://github.com/drumandbytes/eraser/issues/227)) ([c143e50](https://github.com/drumandbytes/eraser/commit/c143e50887933282147cb62eaea91b063218d6a7))

## [1.7.0](https://github.com/drumandbytes/eraser/compare/v1.6.2...v1.7.0) (2026-10-28)


### Features

* **site:** edit request options and custom email template in Settings ([#225](https://github.com/drumandbytes/eraser/issues/225)) ([3d2a7ca](https://github.com/drumandbytes/eraser/commit/3d2a7cae347c445547cf7549f1f6252eabefe6bf))

## [1.6.2](https://github.com/drumandbytes/eraser/compare/v1.6.1...v1.6.2) (2026-10-27)


### Bug Fixes

* **brokers:** clear dead email domains (weekly audit) ([#220](https://github.com/drumandbytes/eraser/issues/220)) ([7b688a2](https://github.com/drumandbytes/eraser/commit/7b688a295048d335a547350aedd74ccc6a258e1b))

## [1.6.1](https://github.com/drumandbytes/eraser/compare/v1.6.0...v1.6.1) (2026-10-26)


### Performance Improvements

* **site:** filter the server-rendered broker rows instead of re-rendering them ([#221](https://github.com/drumandbytes/eraser/issues/221)) ([0683483](https://github.com/drumandbytes/eraser/commit/0683483fb99295781c5f324c5e6f5ffb43727dfe))

## [1.6.0](https://github.com/drumandbytes/eraser/compare/v1.5.8...v1.6.0) (2026-10-25)


### Features

* **site,brokers:** fuller guides, server-rendered directory, llms.txt, researched broker facts ([#219](https://github.com/drumandbytes/eraser/issues/219)) ([cca1f3b](https://github.com/drumandbytes/eraser/commit/cca1f3b1f747457954106be21c1e7f19c086026e))
* **site:** fix SEO audit findings ([#213](https://github.com/drumandbytes/eraser/issues/213)) ([2a3dd18](https://github.com/drumandbytes/eraser/commit/2a3dd182765e122a668864551c4fbf4b80e26dae))


### Bug Fixes

* **ci:** widen timing in the flaky session expiry test ([#217](https://github.com/drumandbytes/eraser/issues/217)) ([2d25d7c](https://github.com/drumandbytes/eraser/commit/2d25d7c453cb4439a1b0506483a59ffbd2f475af))
* **site:** keep full page titles within 60 characters ([#216](https://github.com/drumandbytes/eraser/issues/216)) ([95f10b3](https://github.com/drumandbytes/eraser/commit/95f10b3c948aad5f1cc63a3943a1c9984cc62728))
* **site:** point the docs breadcrumb at the latest version and cap titles at 58 ([#218](https://github.com/drumandbytes/eraser/issues/218)) ([c5a17a6](https://github.com/drumandbytes/eraser/commit/c5a17a6b6d774111de656afab6ed2e36845b7372))
* **site:** rewrite ../ doc links that point into subfolders ([#215](https://github.com/drumandbytes/eraser/issues/215)) ([4ced5e6](https://github.com/drumandbytes/eraser/commit/4ced5e6b2da0f57edd28fa36546294952df2c20d))

## [1.5.8](https://github.com/drumandbytes/eraser/compare/v1.5.7...v1.5.8) (2026-10-24)


### Bug Fixes

* **ci:** build releases and the site with the latest Go 1.26 patch ([#210](https://github.com/drumandbytes/eraser/issues/210)) ([918c947](https://github.com/drumandbytes/eraser/commit/918c947742b34b388044f735e1918596d3621c78))

## [1.5.7](https://github.com/drumandbytes/eraser/compare/v1.5.6...v1.5.7) (2026-10-24)


### Bug Fixes

* **ci:** make govulncheck jobs fetch the latest Go 1.26 patch ([#208](https://github.com/drumandbytes/eraser/issues/208)) ([3a948d3](https://github.com/drumandbytes/eraser/commit/3a948d3189429792cf1d478266d7e09e0e630f38))

## [1.5.6](https://github.com/drumandbytes/eraser/compare/v1.5.5...v1.5.6) (2026-10-20)


### Bug Fixes

* **cask:** remove quarantine with postflight_steps instead of deprecated postflight ([#202](https://github.com/drumandbytes/eraser/issues/202)) ([9c8e274](https://github.com/drumandbytes/eraser/commit/9c8e2748d59b525711e98c32bcaa593192aed4a6))

## [1.5.5](https://github.com/drumandbytes/eraser/compare/v1.5.4...v1.5.5) (2026-10-17)


### Bug Fixes

* **site:** cap page titles at 60 chars before the site suffix ([#200](https://github.com/drumandbytes/eraser/issues/200)) ([cc386e7](https://github.com/drumandbytes/eraser/commit/cc386e7b0cb4f044ae15cf6adae6c91a5cb8a9de))

## [1.5.4](https://github.com/drumandbytes/eraser/compare/v1.5.3...v1.5.4) (2026-10-17)


### Bug Fixes

* **site:** keep noindex docs versions out of the sitemap ([#197](https://github.com/drumandbytes/eraser/issues/197)) ([8a8cb2f](https://github.com/drumandbytes/eraser/commit/8a8cb2f11663874fc5db75d9a704897b1dce7023))

## [1.5.3](https://github.com/drumandbytes/eraser/compare/v1.5.2...v1.5.3) (2026-10-17)


### Bug Fixes

* **a11y:** table header scope in docs and 24px targets in the web UI ([#195](https://github.com/drumandbytes/eraser/issues/195)) ([2d68048](https://github.com/drumandbytes/eraser/commit/2d68048d42cbd4b529b38c51097ef3790553a9b8))

## [1.5.2](https://github.com/drumandbytes/eraser/compare/v1.5.1...v1.5.2) (2026-10-17)


### Bug Fixes

* **a11y:** skip link, labelled nav, table scope and 320px reflow on the website ([#192](https://github.com/drumandbytes/eraser/issues/192)) ([8bfebd5](https://github.com/drumandbytes/eraser/commit/8bfebd5b1dea477fc1f55b5b07f1a396996e435c))

## [1.5.1](https://github.com/drumandbytes/eraser/compare/v1.5.0...v1.5.1) (2026-10-17)


### Bug Fixes

* **a11y:** keyboard and screen-reader fixes for the web UI ([#191](https://github.com/drumandbytes/eraser/issues/191)) ([5e91c43](https://github.com/drumandbytes/eraser/commit/5e91c4381f5e232a1ecc5aa8f4a637a546d5c1fd))

## [1.5.0](https://github.com/drumandbytes/eraser/compare/v1.4.2...v1.5.0) (2026-10-17)


### Features

* **site:** add a favicon to the website and the web UI ([#187](https://github.com/drumandbytes/eraser/issues/187)) ([09f6e66](https://github.com/drumandbytes/eraser/commit/09f6e6633dd8d8a71edde75c3f09f8bcc52c79e3))


### Bug Fixes

* **a11y:** fix contrast, labels and heading order, and scan both UIs in CI ([#189](https://github.com/drumandbytes/eraser/issues/189)) ([125b7a4](https://github.com/drumandbytes/eraser/commit/125b7a4a17d0ea43169f22957feb86f27db2c7dc))
* **site:** redirect /docs/ to the latest release server-side ([#186](https://github.com/drumandbytes/eraser/issues/186)) ([f8ac914](https://github.com/drumandbytes/eraser/commit/f8ac914219efdaeb24cb433281bbedf3c2117818))

## [1.4.2](https://github.com/drumandbytes/eraser/compare/v1.4.1...v1.4.2) (2026-10-17)


### Bug Fixes

* **browser:** make the automation CSP apply, and test the Chrome paths ([#183](https://github.com/drumandbytes/eraser/issues/183)) ([c6daf91](https://github.com/drumandbytes/eraser/commit/c6daf91ce8af277f49e501c0e26d994bfaab0de2))

## [1.4.1](https://github.com/drumandbytes/eraser/compare/v1.4.0...v1.4.1) (2026-10-17)


### Bug Fixes

* **email:** recognise Windows' refused connection and run the full suite on Windows ([#179](https://github.com/drumandbytes/eraser/issues/179)) ([06fabf8](https://github.com/drumandbytes/eraser/commit/06fabf8e80be3e6b479548fb6ef1e644e6190c70))

## [1.4.0](https://github.com/drumandbytes/eraser/compare/v1.3.1...v1.4.0) (2026-10-17)


### Features

* **mcp:** add a feedback form, known limits and the real server version ([#175](https://github.com/drumandbytes/eraser/issues/175)) ([1baa25c](https://github.com/drumandbytes/eraser/commit/1baa25c792c15fa592636c48091d0f8b2d69bc3d))

## [1.3.1](https://github.com/drumandbytes/eraser/compare/v1.3.0...v1.3.1) (2026-10-17)


### Bug Fixes

* **site:** send /docs/ to the latest release ([#171](https://github.com/drumandbytes/eraser/issues/171)) ([f411a7d](https://github.com/drumandbytes/eraser/commit/f411a7de2822ecb3e5179d8de89c433259cebd40))

## [1.3.0](https://github.com/drumandbytes/eraser/compare/v1.2.9...v1.3.0) (2026-10-17)


### Features

* **mcp:** automate removal follow-ups through local agent tools ([#167](https://github.com/drumandbytes/eraser/issues/167)) ([e2d2c9d](https://github.com/drumandbytes/eraser/commit/e2d2c9d2d6460528f87cf008074f0fe1e76c9cbd))
* **mcp:** record which agent changed tasks and pipeline stages ([#168](https://github.com/drumandbytes/eraser/issues/168)) ([b9a6190](https://github.com/drumandbytes/eraser/commit/b9a619057355014e36afbe9972d0b4372d430dcd))
* **pipeline:** mark no-record replies as no_data_held ([#165](https://github.com/drumandbytes/eraser/issues/165)) ([af8a664](https://github.com/drumandbytes/eraser/commit/af8a6643d48660eb0af727baae5d84199e8432d2))
* **site:** versioned documentation with a version menu ([#169](https://github.com/drumandbytes/eraser/issues/169)) ([c3700f6](https://github.com/drumandbytes/eraser/commit/c3700f6fd118edeae0056a60468686ade70ceb0e))

## [1.2.9](https://github.com/drumandbytes/eraser/compare/v1.2.8...v1.2.9) (2026-10-13)


### Bug Fixes

* **audit:** keep broker lists canonical and report dead-end entries ([#162](https://github.com/drumandbytes/eraser/issues/162)) ([0979eb6](https://github.com/drumandbytes/eraser/commit/0979eb6535c6a23abc5324ca2889b6177fd2f930))

## [1.2.8](https://github.com/drumandbytes/eraser/compare/v1.2.7...v1.2.8) (2026-10-13)


### Bug Fixes

* **brokers:** clear dead email domains (weekly audit) ([#157](https://github.com/drumandbytes/eraser/issues/157)) ([ea8226d](https://github.com/drumandbytes/eraser/commit/ea8226d562623d320ef1c95c20c1b9b996f9201c))

## [1.2.7](https://github.com/drumandbytes/eraser/compare/v1.2.6...v1.2.7) (2026-10-04)


### Bug Fixes

* **brokers:** refresh moved opt-out URLs and clear dead ones ([#154](https://github.com/drumandbytes/eraser/issues/154)) ([29bd7bb](https://github.com/drumandbytes/eraser/commit/29bd7bb60a96cfb87eb84e65fd4f0a434860511e))

## [1.2.6](https://github.com/drumandbytes/eraser/compare/v1.2.5...v1.2.6) (2026-10-04)


### Bug Fixes

* **site:** add 404 page, share image and fuller meta descriptions ([#152](https://github.com/drumandbytes/eraser/issues/152)) ([cbdd110](https://github.com/drumandbytes/eraser/commit/cbdd1102d82f966b47498ce681a5c6215729b32f))

## [1.2.5](https://github.com/drumandbytes/eraser/compare/v1.2.4...v1.2.5) (2026-10-04)


### Bug Fixes

* **site:** add trailing slashes to internal links ([#150](https://github.com/drumandbytes/eraser/issues/150)) ([db43878](https://github.com/drumandbytes/eraser/commit/db43878658499769dfaeae39cd148e42b03f6963))

## [1.2.4](https://github.com/drumandbytes/eraser/compare/v1.2.3...v1.2.4) (2026-10-04)


### Bug Fixes

* **web:** open the browser only once serve is listening; no panic on an early Ctrl+C ([a47f0e4](https://github.com/drumandbytes/eraser/commit/a47f0e48bf4a03a77030784ea836afef711bb504))

## [1.2.3](https://github.com/drumandbytes/eraser/compare/v1.2.2...v1.2.3) (2026-10-04)


### Bug Fixes

* **send:** the daily cap no longer counts brokers that have no email ([90cf4a5](https://github.com/drumandbytes/eraser/commit/90cf4a5489aef4cf80e361de2b9a31557d7f6193))

## [1.2.2](https://github.com/drumandbytes/eraser/compare/v1.2.1...v1.2.2) (2026-10-03)


### Bug Fixes

* **browser:** eraser fill no longer fails every form after the first ([150eced](https://github.com/drumandbytes/eraser/commit/150ecedfe4a3db188cab3252f9f782f9dc1a0f36))

## [1.2.1](https://github.com/drumandbytes/eraser/compare/v1.2.0...v1.2.1) (2026-10-03)


### Bug Fixes

* **inbox:** monitor --watch no longer hangs on the first new email ([924828f](https://github.com/drumandbytes/eraser/commit/924828f0722df09b712fba034e908c2d40b95b2a))
* **web:** show "No pending brokers" when a default Send all has nothing to send ([fbecae4](https://github.com/drumandbytes/eraser/commit/fbecae4cf5267693e06602e27dfda751fbabb30a))

## [1.2.0](https://github.com/drumandbytes/eraser/compare/v1.1.0...v1.2.0) (2026-10-03)


### Features

* **web:** export evidence, mark bounced and update the broker list ([#124](https://github.com/drumandbytes/eraser/issues/124)) ([b1bfbe3](https://github.com/drumandbytes/eraser/commit/b1bfbe34ca54aef672bff4f4c75047567aca14e3))


### Bug Fixes

* **brokers:** keep your own broker entries across list updates; add them from the web ([#126](https://github.com/drumandbytes/eraser/issues/126)) ([1d7147d](https://github.com/drumandbytes/eraser/commit/1d7147d0beda302d1e9eead3d54bc2a0fbaf3e4c))

## [1.1.0](https://github.com/drumandbytes/eraser/compare/v1.0.0...v1.1.0) (2026-10-03)


### Features

* **cli:** multi-value --region/--category on draft, mark-sent, list-brokers, audit-brokers ([#121](https://github.com/drumandbytes/eraser/issues/121)) ([3c98f4f](https://github.com/drumandbytes/eraser/commit/3c98f4fe7b7398ce1dae35481e547e2d58d1dfad))
* **web:** edit name variants, other emails/phones, previous addresses and date of birth ([#122](https://github.com/drumandbytes/eraser/issues/122)) ([d102181](https://github.com/drumandbytes/eraser/commit/d1021810bd6dd031f1a86c8fdf25c9f930df87e8))

## [1.0.0](https://github.com/drumandbytes/eraser/compare/v0.11.2...v1.0.0) (2026-10-03)


### Miscellaneous Chores

* release 1.0.0 ([#117](https://github.com/drumandbytes/eraser/issues/117)) ([0d2c3ef](https://github.com/drumandbytes/eraser/commit/0d2c3ef2a83ec388c87a1f1c157b7db73c9cd2cb))

## [0.11.2](https://github.com/drumandbytes/eraser/compare/v0.11.1...v0.11.2) (2026-10-03)


### Bug Fixes

* **web:** profile saves no longer erase fields the form doesn't show ([#115](https://github.com/drumandbytes/eraser/issues/115)) ([d8edbd7](https://github.com/drumandbytes/eraser/commit/d8edbd7cc3ba2e6ff8f22a98d593ef6b72670d04))

## [0.11.1](https://github.com/drumandbytes/eraser/compare/v0.11.0...v0.11.1) (2026-10-03)


### Bug Fixes

* **release:** clear Gatekeeper quarantine in the Homebrew cask ([#112](https://github.com/drumandbytes/eraser/issues/112)) ([1f7c6b6](https://github.com/drumandbytes/eraser/commit/1f7c6b62397f26386573b7b9c607244b78036df9))
* **web:** empty provider dropdown on the setup profile step ([#113](https://github.com/drumandbytes/eraser/issues/113)) ([759b1ef](https://github.com/drumandbytes/eraser/commit/759b1eff33c5a791dfc34ccd6810e29c874974e4))

## [0.11.0](https://github.com/drumandbytes/eraser/compare/v0.10.0...v0.11.0) (2026-10-03)


### Features

* **config:** settle the config format before 1.0 ([#108](https://github.com/drumandbytes/eraser/issues/108)) ([fdd9915](https://github.com/drumandbytes/eraser/commit/fdd991571cc4194b28616ef9dae61381bfd63118))


### Bug Fixes

* **cli:** 1.0 readiness fixes and stability policy ([#110](https://github.com/drumandbytes/eraser/issues/110)) ([cfc279c](https://github.com/drumandbytes/eraser/commit/cfc279c3c1776e859b00fd18265d62fa9e64c0ac))

## [0.10.0](https://github.com/drumandbytes/eraser/compare/v0.9.2...v0.10.0) (2026-10-03)


### Features

* **email:** provider presets + STARTTLS for non-Gmail accounts ([#106](https://github.com/drumandbytes/eraser/issues/106)) ([d04a680](https://github.com/drumandbytes/eraser/commit/d04a6809672dac7f86c5b5e1e73c81fa15ebe914))

## [0.9.2](https://github.com/drumandbytes/eraser/compare/v0.9.1...v0.9.2) (2026-10-03)


### Bug Fixes

* **brokers:** place-exchange needs MAID, not email ([#104](https://github.com/drumandbytes/eraser/issues/104)) ([6d3f91c](https://github.com/drumandbytes/eraser/commit/6d3f91c7a384b420b90c6fa56818e0a6267505b4))

## [0.9.1](https://github.com/drumandbytes/eraser/compare/v0.9.0...v0.9.1) (2026-09-29)


### Bug Fixes

* **brokers:** route Narvar to DSAR form ([#100](https://github.com/drumandbytes/eraser/issues/100)) ([e51eaef](https://github.com/drumandbytes/eraser/commit/e51eaef5845f3853a217a47f3dd76eb4b760e63b))

## [0.9.0](https://github.com/drumandbytes/eraser/compare/v0.8.5...v0.9.0) (2026-09-27)


### Features

* **auto:** eraser auto + OS scheduler (launchd/systemd) ([#95](https://github.com/drumandbytes/eraser/issues/95)) ([1b0a304](https://github.com/drumandbytes/eraser/commit/1b0a3049da771a8e70e5b97f544bec456296342b))
* **web:** automation settings + in-app scheduler ([#97](https://github.com/drumandbytes/eraser/issues/97)) ([c48885c](https://github.com/drumandbytes/eraser/commit/c48885cb285a628138182e3b87e5434558bb94a0))


### Bug Fixes

* **email:** send and record a real Message-ID header ([7251c39](https://github.com/drumandbytes/eraser/commit/7251c39fa39a571533f93b51064645ecbe6bc87d))
* **inbox:** new replies from web scans and monitor --watch advance pipeline status ([7251c39](https://github.com/drumandbytes/eraser/commit/7251c39fa39a571533f93b51064645ecbe6bc87d))
* **inbox:** web scans no longer archive unrelated INBOX messages ([7251c39](https://github.com/drumandbytes/eraser/commit/7251c39fa39a571533f93b51064645ecbe6bc87d))
* **web:** scan, setup and send-status messages render with the app's styles ([7251c39](https://github.com/drumandbytes/eraser/commit/7251c39fa39a571533f93b51064645ecbe6bc87d))

## [0.8.5](https://github.com/drumandbytes/eraser/compare/v0.8.4...v0.8.5) (2026-09-27)


### Bug Fixes

* **send:** prioritize never/oldest-sent brokers under daily cap ([#93](https://github.com/drumandbytes/eraser/issues/93)) ([5d9760f](https://github.com/drumandbytes/eraser/commit/5d9760f23b07830cd53deffa315cc315a3351be0))

## [0.8.4](https://github.com/drumandbytes/eraser/compare/v0.8.3...v0.8.4) (2026-09-27)


### Performance Improvements

* **inbox,history:** envelope-first IMAP fetch, SQLite WAL + busy_timeout ([#91](https://github.com/drumandbytes/eraser/issues/91)) ([06bd6ab](https://github.com/drumandbytes/eraser/commit/06bd6abed8e2e090692ebc35e12f455398894767))

## [0.8.3](https://github.com/drumandbytes/eraser/compare/v0.8.2...v0.8.3) (2026-09-26)


### Bug Fixes

* **brokers:** First Orion ceased, Sovrn device-level note ([#88](https://github.com/drumandbytes/eraser/issues/88)) ([ef89b06](https://github.com/drumandbytes/eraser/commit/ef89b06e39b39f6fca1999d439fa77db8e22cecc))

## [0.8.2](https://github.com/drumandbytes/eraser/compare/v0.8.1...v0.8.2) (2026-09-24)


### Bug Fixes

* **release:** add trailing slash to cask homepage ([#82](https://github.com/drumandbytes/eraser/issues/82)) ([c41d938](https://github.com/drumandbytes/eraser/commit/c41d9388e0d5fe529fc84c06dee083d36e1f7fcd))

## [0.8.1](https://github.com/drumandbytes/eraser/compare/v0.8.0...v0.8.1) (2026-09-23)


### Bug Fixes

* **brokers:** add Perion (device-id-only, no email path) ([#79](https://github.com/drumandbytes/eraser/issues/79)) ([4b50e5f](https://github.com/drumandbytes/eraser/commit/4b50e5fd7767baff3e2131ecc11fcac068444a38))

## [0.8.0](https://github.com/drumandbytes/eraser/compare/v0.7.4...v0.8.0) (2026-09-23)


### Features

* **profiles:** dedicated email account per profile ([#76](https://github.com/drumandbytes/eraser/issues/76)) ([ddb9418](https://github.com/drumandbytes/eraser/commit/ddb94183c5c2a06aab817a0c538390c8ebea201b))

## [0.7.4](https://github.com/drumandbytes/eraser/compare/v0.7.3...v0.7.4) (2026-09-20)


### Bug Fixes

* stop path-filtering the workflow that hosts the required-check gate ([#72](https://github.com/drumandbytes/eraser/issues/72)) ([1b03bbd](https://github.com/drumandbytes/eraser/commit/1b03bbd11a87bef747d4e6947da8f72e85cd9eb5))

## [0.7.3](https://github.com/drumandbytes/eraser/compare/v0.7.2...v0.7.3) (2026-09-19)


### Bug Fixes

* **site:** unique broker metadata, jurisdiction-correct legal text, noindex dead ends ([#70](https://github.com/drumandbytes/eraser/issues/70)) ([99fabd2](https://github.com/drumandbytes/eraser/commit/99fabd2fed9000d27de66f0c385a90694b3e2447))

## [0.7.2](https://github.com/drumandbytes/eraser/compare/v0.7.1...v0.7.2) (2026-09-18)


### Bug Fixes

* **brokers:** mark NexSales as requires-id ([#67](https://github.com/drumandbytes/eraser/issues/67)) ([df1b15f](https://github.com/drumandbytes/eraser/commit/df1b15f7cdd90660b5670c7577f5a7efa1e19283))

## [0.7.1](https://github.com/drumandbytes/eraser/compare/v0.7.0...v0.7.1) (2026-09-14)


### Bug Fixes

* **brokers:** mark Irys and CRISIL as device-id/ID-required, name operator ([#64](https://github.com/drumandbytes/eraser/issues/64)) ([578f199](https://github.com/drumandbytes/eraser/commit/578f19922a056ebf2c2a41bfd5afad355a5ae049))

## [0.7.0](https://github.com/drumandbytes/eraser/compare/v0.6.1...v0.7.0) (2026-09-12)


### Features

* **brokers:** verified registry-sourced list, custom list config, audit auto-prune ([#55](https://github.com/drumandbytes/eraser/issues/55)) ([460a8b8](https://github.com/drumandbytes/eraser/commit/460a8b8ab9f2b22ec90c1c2cbc3befa32063bfd5))

## [0.6.1](https://github.com/drumandbytes/eraser/compare/v0.6.0...v0.6.1) (2026-09-12)


### Bug Fixes

* **web:** restore manual response review flow ([#57](https://github.com/drumandbytes/eraser/issues/57)) ([469145c](https://github.com/drumandbytes/eraser/commit/469145c24722fbc3745cc415ea5a056297231c11))

## [0.6.0](https://github.com/drumandbytes/eraser/compare/v0.5.4...v0.6.0) (2026-09-07)


### Features

* **brokers:** restore a verified contact for Cross Pixel Media ([#47](https://github.com/drumandbytes/eraser/issues/47)) ([7d717a4](https://github.com/drumandbytes/eraser/commit/7d717a4a4284b50cd34a8562549b17864fa0437a))

## [0.5.4](https://github.com/drumandbytes/eraser/compare/v0.5.3...v0.5.4) (2026-09-07)


### Bug Fixes

* **brokers:** drop Cross Pixel Media's undeliverable contact ([#45](https://github.com/drumandbytes/eraser/issues/45)) ([acf5205](https://github.com/drumandbytes/eraser/commit/acf52050bf2d875e58374e8909f5841878dab860))

## [0.5.3](https://github.com/drumandbytes/eraser/compare/v0.5.2...v0.5.3) (2026-09-07)


### Bug Fixes

* **audit:** stop reporting blocked sites as dead brokers ([#43](https://github.com/drumandbytes/eraser/issues/43)) ([895419d](https://github.com/drumandbytes/eraser/commit/895419da3e7b89126c7a0a23569e8e55f31369ae))

## [0.5.2](https://github.com/drumandbytes/eraser/compare/v0.5.1...v0.5.2) (2026-09-07)


### Bug Fixes

* **site:** drop the manual beacon, let the edge inject it ([#40](https://github.com/drumandbytes/eraser/issues/40)) ([2fa04a6](https://github.com/drumandbytes/eraser/commit/2fa04a6bb06b7c9152ab408192200cc4a56dc417))

## [0.5.1](https://github.com/drumandbytes/eraser/compare/v0.5.0...v0.5.1) (2026-09-06)


### Bug Fixes

* **site:** load the beacon as a module, not a deferred script ([#38](https://github.com/drumandbytes/eraser/issues/38)) ([f05dd38](https://github.com/drumandbytes/eraser/commit/f05dd3827dce9d0374883b2ce4704094ffd2e60b))

## [0.5.0](https://github.com/drumandbytes/eraser/compare/v0.4.1...v0.5.0) (2026-09-06)


### Features

* **site:** add Cloudflare Web Analytics to the public site ([#36](https://github.com/drumandbytes/eraser/issues/36)) ([69b56ce](https://github.com/drumandbytes/eraser/commit/69b56ce396f86d8f8e38b5d1b8c6a1290c787f2b))

## [0.4.1](https://github.com/drumandbytes/eraser/compare/v0.4.0...v0.4.1) (2026-09-06)


### Bug Fixes

* **ci:** opt into app-token merge, so releases actually finish ([#34](https://github.com/drumandbytes/eraser/issues/34)) ([873d0b1](https://github.com/drumandbytes/eraser/commit/873d0b1def2feef9a310acdb46390b773f3da5bb))

## [0.4.0](https://github.com/drumandbytes/eraser/compare/v0.3.2...v0.4.0) (2026-09-04)


### Features

* **ci:** adopt release-please for automated releases ([#29](https://github.com/drumandbytes/eraser/issues/29)) ([5097ed8](https://github.com/drumandbytes/eraser/commit/5097ed860f45ff7a3a886b679a32712567f294ce))
* **seo:** sitemap reference in robots.txt + OG/JSON-LD metadata ([72d9f93](https://github.com/drumandbytes/eraser/commit/72d9f932f24b01eed18bfd2c2df860aa866d70ee))
* **seo:** sitemap reference in robots.txt + OG/JSON-LD metadata ([412a2a7](https://github.com/drumandbytes/eraser/commit/412a2a75407edbb9953526909db19854e3802e87))


### Bug Fixes

* **brokers:** Project Applecart no longer accepts email erasure requests ([#32](https://github.com/drumandbytes/eraser/issues/32)) ([d4986a0](https://github.com/drumandbytes/eraser/commit/d4986a0e2130a98a36a403055509c6e54f02f804))
