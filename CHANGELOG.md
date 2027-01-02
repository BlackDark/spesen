# Changelog

## [0.13.2](https://github.com/BlackDark/spesen/compare/v0.13.1...v0.13.2) (2027-01-02)


### Bug Fixes

* **deps:** update module github.com/zitadel/oidc/v3 to v3.57.1 ([#229](https://github.com/BlackDark/spesen/issues/229)) ([bd33dd1](https://github.com/BlackDark/spesen/commit/bd33dd196c2e21b474d7824604b53c672c0b3c38))


### Refactoring

* **deps:** update dependency @tanstack/react-query to v5.109.0 ([#230](https://github.com/BlackDark/spesen/issues/230)) ([0366d47](https://github.com/BlackDark/spesen/commit/0366d4717d63e1df4c297ca04099a806c18ed92f))
* **deps:** update dependency lucide-react to v1.97.0 ([#234](https://github.com/BlackDark/spesen/issues/234)) ([4eb9612](https://github.com/BlackDark/spesen/commit/4eb96121e539979a6d2a81803e8e1e4d3d9187d4))

## [0.13.1](https://github.com/BlackDark/spesen/compare/v0.13.0...v0.13.1) (2026-12-31)


### Bug Fixes

* **export:** export claims with PDF 2.0 receipts ([9e02ac6](https://github.com/BlackDark/spesen/commit/9e02ac6e0baaa089e10d72a368f6e804a7b6e96f))
* **web:** make status banners show one icon and color per state ([#223](https://github.com/BlackDark/spesen/issues/223)) ([b89c531](https://github.com/BlackDark/spesen/commit/b89c531df6486bda2e9d2cff301cabada78a2023))


### Refactoring

* **deps:** update dependency @tanstack/react-router to v1.172.0 ([#217](https://github.com/BlackDark/spesen/issues/217)) ([245e838](https://github.com/BlackDark/spesen/commit/245e838d1bfb8e8eaec965845264f88810651ace))
* **export:** unexport Typst compile with options struct ([6cbcb83](https://github.com/BlackDark/spesen/commit/6cbcb8320e94e55326c25726eb7331772aedc3f6))

## [0.13.0](https://github.com/BlackDark/spesen/compare/v0.12.1...v0.13.0) (2026-12-26)


### Features

* **auth:** end the user's other sessions on a password change ([#204](https://github.com/BlackDark/spesen/issues/204)) ([2d2aea9](https://github.com/BlackDark/spesen/commit/2d2aea96fafd1bee78f66635d16e7d6325f8a1a0))


### Bug Fixes

* delete expenses safely, keep file extensions, fix blocker order ([#203](https://github.com/BlackDark/spesen/issues/203)) ([fe5420a](https://github.com/BlackDark/spesen/commit/fe5420a57164cbed1fbcddfec73d7416b34c1609))
* **deps:** update go modules (non-major) ([#211](https://github.com/BlackDark/spesen/issues/211)) ([0150e6e](https://github.com/BlackDark/spesen/commit/0150e6ebe108275ef0bb3d7387787327c9acf218))
* **expenses:** reject VAT portions that crash the calculation ([#201](https://github.com/BlackDark/spesen/issues/201)) ([f617caa](https://github.com/BlackDark/spesen/commit/f617caab65e8ceb096ecb486405d662ff06bdb88))
* **web:** show foreign amounts with the decimals of their currency ([#202](https://github.com/BlackDark/spesen/issues/202)) ([036547b](https://github.com/BlackDark/spesen/commit/036547bdfa1c953cc4a2c03f6ad9e08a66774651))


### Refactoring

* **deps:** update dependencies (non-major) ([#212](https://github.com/BlackDark/spesen/issues/212)) ([1e0f2dd](https://github.com/BlackDark/spesen/commit/1e0f2dd30b0b901bec255d86ad1a848a8df731a3))
* **deps:** update dependency lucide-react to v1.96.0 ([#213](https://github.com/BlackDark/spesen/issues/213)) ([54a75c3](https://github.com/BlackDark/spesen/commit/54a75c3b8e7873288743d7a30c88288433132913))
* remove unused calculation input and duplicated rules ([#200](https://github.com/BlackDark/spesen/issues/200)) ([5bf5f75](https://github.com/BlackDark/spesen/commit/5bf5f75f573db9afd3d4b8043cdfd9f75c0c40a2))

## [0.12.1](https://github.com/BlackDark/spesen/compare/v0.12.0...v0.12.1) (2026-12-22)


### Refactoring

* **web:** generate the API client with Orval ([#197](https://github.com/BlackDark/spesen/issues/197)) ([023ddb7](https://github.com/BlackDark/spesen/commit/023ddb7ba11984ce9b23b386d7e6e0a8905ebfe4))

## [0.12.0](https://github.com/BlackDark/spesen/compare/v0.11.0...v0.12.0) (2026-12-21)


### Features

* **export:** add a summary PDF without receipt pages ([#196](https://github.com/BlackDark/spesen/issues/196)) ([4d1d1f5](https://github.com/BlackDark/spesen/commit/4d1d1f5aab0fc310c23cf01165329940afc431eb))
* **export:** name the claim's key facts for document-reading tools ([#195](https://github.com/BlackDark/spesen/issues/195)) ([7c81688](https://github.com/BlackDark/spesen/commit/7c8168858e41913d085e03caa6ccf8de8fc18ccb))


### Refactoring

* **deps:** update dependency lucide-react to v1.94.0 ([#192](https://github.com/BlackDark/spesen/issues/192)) ([e93e351](https://github.com/BlackDark/spesen/commit/e93e3510159f60ccdf84f9acbcf7258df302e838))

## [0.11.0](https://github.com/BlackDark/spesen/compare/v0.10.0...v0.11.0) (2026-12-19)


### Features

* add year filter and text search to list pages ([#187](https://github.com/BlackDark/spesen/issues/187)) ([1e76925](https://github.com/BlackDark/spesen/commit/1e76925e33a6f78bb3def2415862b5e6333f2bf9))


### Bug Fixes

* **deps:** update module golang.org/x/net to v0.65.0 ([#182](https://github.com/BlackDark/spesen/issues/182)) ([a8fd235](https://github.com/BlackDark/spesen/commit/a8fd235e0879a1c898abc99a0571aacd064adbb4))

## [0.10.0](https://github.com/BlackDark/spesen/compare/v0.9.0...v0.10.0) (2026-12-19)


### Features

* add status tabs to list pages ([#186](https://github.com/BlackDark/spesen/issues/186)) ([55de404](https://github.com/BlackDark/spesen/commit/55de40429b171af4a3a553539968887645d42861))


### Bug Fixes

* **deps:** update module github.com/anthropics/anthropic-sdk-go/v2 to v2.25.0 ([#181](https://github.com/BlackDark/spesen/issues/181)) ([80cb2bf](https://github.com/BlackDark/spesen/commit/80cb2bf619dedd00570817b576b800fc7a6f0dab))


### Refactoring

* **deps:** update dependencies (non-major) ([#180](https://github.com/BlackDark/spesen/issues/180)) ([35388cb](https://github.com/BlackDark/spesen/commit/35388cbd56ae2076797a336abde632d55b4ebe85))
* **deps:** update dependency lucide-react to v1.93.0 ([#184](https://github.com/BlackDark/spesen/issues/184)) ([7181f41](https://github.com/BlackDark/spesen/commit/7181f41d73bfe9191f23aa09f89ab5a6c5bbc1cd))

## [0.9.0](https://github.com/BlackDark/spesen/compare/v0.8.1...v0.9.0) (2026-12-18)


### Features

* **mcp:** let agents read and file receipts over MCP ([#170](https://github.com/BlackDark/spesen/issues/170)) ([c46b09f](https://github.com/BlackDark/spesen/commit/c46b09ff5e99f6d5d48149058ade895b5af8632b))


### Bug Fixes

* **mcp:** cap agent receipt notes; follow up review fixes ([#172](https://github.com/BlackDark/spesen/issues/172)) ([2b81edc](https://github.com/BlackDark/spesen/commit/2b81edc35ccda072ca03e3294302e978a77a99de))

## [0.8.1](https://github.com/BlackDark/spesen/compare/v0.8.0...v0.8.1) (2026-12-16)


### Bug Fixes

* **web:** show the whole claims label in the phone navigation ([#168](https://github.com/BlackDark/spesen/issues/168)) ([c37b581](https://github.com/BlackDark/spesen/commit/c37b5811defae22a93fc4adb9a33ee584bb8b3c6))


### Refactoring

* **web:** move the remaining elements to shadcn ([#166](https://github.com/BlackDark/spesen/issues/166)) ([b9a343f](https://github.com/BlackDark/spesen/commit/b9a343ff10b9f3bf9bcb49adedd64750d7c4c7d3))

## [0.8.0](https://github.com/BlackDark/spesen/compare/v0.7.1...v0.8.0) (2026-12-16)


### Features

* explain warnings on hover and in the opened item ([#164](https://github.com/BlackDark/spesen/issues/164)) ([26a7f99](https://github.com/BlackDark/spesen/commit/26a7f9928074f8e85fed0be454267fcf7cb052ce))
* settings sections, connection tests and import log ([#161](https://github.com/BlackDark/spesen/issues/161)) ([4362c54](https://github.com/BlackDark/spesen/commit/4362c5488747c04c1d80d885e8c140bbe0fb969b))


### Bug Fixes

* **web:** keep the receipt when saving during an upload ([#163](https://github.com/BlackDark/spesen/issues/163)) ([d62a54d](https://github.com/BlackDark/spesen/commit/d62a54d8941a886509677f85b3a5a80ac81b32e5))


### Refactoring

* **web:** move the base components to shadcn ([#165](https://github.com/BlackDark/spesen/issues/165)) ([886f709](https://github.com/BlackDark/spesen/commit/886f7091fa53adb26dcc16a51ab566ddec32389d))

## [0.7.1](https://github.com/BlackDark/spesen/compare/v0.7.0...v0.7.1) (2026-12-16)


### Refactoring

* tidy backend, web app, tests and docs ([#159](https://github.com/BlackDark/spesen/issues/159)) ([61366f2](https://github.com/BlackDark/spesen/commit/61366f2194f50db88f324b57437d67a37abfea9e))

## [0.7.0](https://github.com/BlackDark/spesen/compare/v0.6.0...v0.7.0) (2026-12-16)


### Features

* **calc:** apply the rate of another country when the BMF table lists none ([#157](https://github.com/BlackDark/spesen/issues/157)) ([fe29885](https://github.com/BlackDark/spesen/commit/fe29885482200dcdf0ea6437034fe90ea410fa25)), closes [#154](https://github.com/BlackDark/spesen/issues/154)
* **rates:** add provisional foreign rates for 2027 ([#158](https://github.com/BlackDark/spesen/issues/158)) ([1a473be](https://github.com/BlackDark/spesen/commit/1a473be5a9586f94218300c51720e18d691ade1a))


### Documentation

* name the official rate sources and the steps to add a year ([#155](https://github.com/BlackDark/spesen/issues/155)) ([1976538](https://github.com/BlackDark/spesen/commit/19765387c50a67a48aa6660bf33f63625a7a58f7))

## [0.6.0](https://github.com/BlackDark/spesen/compare/v0.5.0...v0.6.0) (2026-12-16)


### Features

* **calc:** check the recipient of invoices above EUR 250 ([#151](https://github.com/BlackDark/spesen/issues/151)) ([05ce99f](https://github.com/BlackDark/spesen/commit/05ce99fb9ecfa972f0d0f77c8bc9f3757e47eac8))
* **receipts:** import receipts from a WebDAV folder ([#150](https://github.com/BlackDark/spesen/issues/150)) ([6780241](https://github.com/BlackDark/spesen/commit/6780241c05441d7c912e2e8357d9f0f8d71cf35a)), closes [#147](https://github.com/BlackDark/spesen/issues/147)
* **receipts:** read receipts with an LLM ([#146](https://github.com/BlackDark/spesen/issues/146)) ([bf2a6a3](https://github.com/BlackDark/spesen/commit/bf2a6a3f98ec55e0e7db461556e45b7ba211ca39))
* **trips:** suggest a provided meal from business hospitality ([#152](https://github.com/BlackDark/spesen/issues/152)) ([a73001e](https://github.com/BlackDark/spesen/commit/a73001e679b07510ffadbf8d667715fa13484b05)), closes [#42](https://github.com/BlackDark/spesen/issues/42)


### Documentation

* record the rate audit and the basis of the mileage rates ([#153](https://github.com/BlackDark/spesen/issues/153)) ([bc8b0ae](https://github.com/BlackDark/spesen/commit/bc8b0ae87afd7d37fe0c66943b0c41c1eb992963))

## [0.5.0](https://github.com/BlackDark/spesen/compare/v0.4.0...v0.5.0) (2026-12-15)


### Features

* **calc:** warn about meals above EUR 60 ([#143](https://github.com/BlackDark/spesen/issues/143)) ([83161ac](https://github.com/BlackDark/spesen/commit/83161ac82e67f2483f6afbd6f64f781ebcd7591d)), closes [#42](https://github.com/BlackDark/spesen/issues/42)
* **web:** show app version link in sidebar footer ([#145](https://github.com/BlackDark/spesen/issues/145)) ([29586b7](https://github.com/BlackDark/spesen/commit/29586b7f14b2ab653db2e72a1ec3a710f1cb4a42))


### Bug Fixes

* **calc:** keep other trips' allowance on an excluded day ([#142](https://github.com/BlackDark/spesen/issues/142)) ([9af4e0a](https://github.com/BlackDark/spesen/commit/9af4e0a8ad3b8af62e0406b0c4c65698e96fd8ce)), closes [#135](https://github.com/BlackDark/spesen/issues/135)

## [0.4.0](https://github.com/BlackDark/spesen/compare/v0.3.0...v0.4.0) (2026-12-15)


### Features

* **calc:** block special itinerary days without a schedule ([#134](https://github.com/BlackDark/spesen/issues/134)) ([87f1d8d](https://github.com/BlackDark/spesen/commit/87f1d8dae644e7b3d79e75243909a82b8f56161f))
* **calc:** warn about the three-month limit ([#136](https://github.com/BlackDark/spesen/issues/136)) ([8b34d41](https://github.com/BlackDark/spesen/commit/8b34d41f55a3b8628568b71ca4013eebcd3e316e))
* **rates:** let admins override a rate with a reason ([#137](https://github.com/BlackDark/spesen/issues/137)) ([1a05b95](https://github.com/BlackDark/spesen/commit/1a05b9587f11fbc117a00c8b7cb6ceb6f994e197)), closes [#41](https://github.com/BlackDark/spesen/issues/41)
* **receipts:** preview every PDF page, strip image metadata from claims ([#138](https://github.com/BlackDark/spesen/issues/138)) ([8a32f5d](https://github.com/BlackDark/spesen/commit/8a32f5db58f25dd2c8d5be0e3065e25e5215bace)), closes [#44](https://github.com/BlackDark/spesen/issues/44)
* **storage:** keep receipts and exports in an S3 bucket ([#140](https://github.com/BlackDark/spesen/issues/140)) ([8a3511d](https://github.com/BlackDark/spesen/commit/8a3511d37fc9645a221a702f04262694dbe56503)), closes [#92](https://github.com/BlackDark/spesen/issues/92)


### Bug Fixes

* **deps:** update go modules (non-major) ([#108](https://github.com/BlackDark/spesen/issues/108)) ([87013b7](https://github.com/BlackDark/spesen/commit/87013b78837275ef898d2fd85268a32834074463))
* **deps:** update module github.com/zitadel/oidc/v3 to v3.55.1 ([#127](https://github.com/BlackDark/spesen/issues/127)) ([cdeb362](https://github.com/BlackDark/spesen/commit/cdeb3626150ace4ae1804ada325c3c4c31bdd234))
* **rates:** add missing rate years to existing databases ([#132](https://github.com/BlackDark/spesen/issues/132)) ([bd55719](https://github.com/BlackDark/spesen/commit/bd557192fc6c448131d5a30d0322867fd395f161)), closes [#131](https://github.com/BlackDark/spesen/issues/131)
* **web:** return focus after closing expense dialog, test gaps ([#139](https://github.com/BlackDark/spesen/issues/139)) ([2364d5d](https://github.com/BlackDark/spesen/commit/2364d5db064409d092a646795f6e0570f4bf860d))


### Refactoring

* **deps:** update dependencies (non-major) ([#109](https://github.com/BlackDark/spesen/issues/109)) ([da67b5b](https://github.com/BlackDark/spesen/commit/da67b5ba474d05af775910a0267d7e47567d6f2f))
* **deps:** update dependencies (non-major) ([#121](https://github.com/BlackDark/spesen/issues/121)) ([cb57fc2](https://github.com/BlackDark/spesen/commit/cb57fc29abeb067f7eb89c46aeae437b99ad4aad))


### Documentation

* **data:** describe the rate data as project documentation ([#133](https://github.com/BlackDark/spesen/issues/133)) ([112e58f](https://github.com/BlackDark/spesen/commit/112e58f69a79ec187435a5d1026755cc2ff76db2)), closes [#46](https://github.com/BlackDark/spesen/issues/46)

## [0.3.0](https://github.com/BlackDark/spesen/compare/v0.2.2...v0.3.0) (2026-12-03)


### Features

* download claim PDF instead of opening it ([#102](https://github.com/BlackDark/spesen/issues/102)) ([93cab06](https://github.com/BlackDark/spesen/commit/93cab0662799257b33cac7d46661f9ae8b04d885)), closes [#101](https://github.com/BlackDark/spesen/issues/101)
* **web:** quarter and year picker for the claim period ([#104](https://github.com/BlackDark/spesen/issues/104)) ([dd2403b](https://github.com/BlackDark/spesen/commit/dd2403b418e0acd3e527a8f3cb9f98e25dc98d32))


### Bug Fixes

* **web:** align and theme native date picker icons ([#105](https://github.com/BlackDark/spesen/issues/105)) ([d42587a](https://github.com/BlackDark/spesen/commit/d42587ad576fd76e1b45a713ca93909fc51a0a7e))

## [0.2.2](https://github.com/BlackDark/spesen/compare/v0.2.1...v0.2.2) (2026-12-03)


### Bug Fixes

* **deps:** update go modules (non-major) ([#89](https://github.com/BlackDark/spesen/issues/89)) ([1e7d440](https://github.com/BlackDark/spesen/commit/1e7d440e692ec483f47b2ff09076705344bc70b6))
* pull the spesen image in compose ([#80](https://github.com/BlackDark/spesen/issues/80)) ([30241b1](https://github.com/BlackDark/spesen/commit/30241b1944629b0246e487a22c958e5bac064c95))


### Refactoring

* **deps:** update dependencies (non-major) ([#90](https://github.com/BlackDark/spesen/issues/90)) ([86e69d8](https://github.com/BlackDark/spesen/commit/86e69d8c332acfe6a4ba0c41a74e6647ee8236ec))


### Documentation

* move open work and extensions to GitHub issues ([#97](https://github.com/BlackDark/spesen/issues/97)) ([7534496](https://github.com/BlackDark/spesen/commit/7534496bde1275639e92a893910a220fa53cb5c9))
* remove DECISIONS.md; state decisions where they apply ([#99](https://github.com/BlackDark/spesen/issues/99)) ([efa07a7](https://github.com/BlackDark/spesen/commit/efa07a76c3bcbb5f867dfcc44dc840690a895f48))
* remove STATUS.md; track gaps as issues ([#98](https://github.com/BlackDark/spesen/issues/98)) ([f68d10b](https://github.com/BlackDark/spesen/commit/f68d10b961909dfd4e8fca42872376583d1e0e76))

## [0.2.1](https://github.com/BlackDark/spesen/compare/v0.2.0...v0.2.1) (2026-11-20)


### Bug Fixes

* **deps:** update go modules (non-major) ([#61](https://github.com/BlackDark/spesen/issues/61)) ([2c35eea](https://github.com/BlackDark/spesen/commit/2c35eea468682fc76b85ccaefdc2eed49f8988dc))
* **deps:** update go modules (non-major) ([#74](https://github.com/BlackDark/spesen/issues/74)) ([57ba907](https://github.com/BlackDark/spesen/commit/57ba90740f388cc4d7975856983f8083f8496e6a))


### Refactoring

* **deps:** update dependencies (non-major) ([#62](https://github.com/BlackDark/spesen/issues/62)) ([726dbb2](https://github.com/BlackDark/spesen/commit/726dbb2830e2493e6d49d453ffae16ce9a63b37b))
* **deps:** update dependencies (non-major) ([#75](https://github.com/BlackDark/spesen/issues/75)) ([842b095](https://github.com/BlackDark/spesen/commit/842b095807c26210698dbdd1257dc2c942282376))

## [0.2.0](https://github.com/BlackDark/spesen/compare/v0.1.2...v0.2.0) (2026-11-05)


### Features

* **web:** confirm receipts while creating a trip ([#47](https://github.com/BlackDark/spesen/issues/47)) ([43fe77a](https://github.com/BlackDark/spesen/commit/43fe77ab755d6c768b7b54ad94c1b43a4e81fb75))


### Bug Fixes

* **ci:** grant contents read to the release-please publish job ([#37](https://github.com/BlackDark/spesen/issues/37)) ([3e930af](https://github.com/BlackDark/spesen/commit/3e930af8750ae62fd8de6e6414d6a5138f2147bd))
* **deps:** update all patch/pin/digest updates ([#20](https://github.com/BlackDark/spesen/issues/20)) ([b7b89e8](https://github.com/BlackDark/spesen/commit/b7b89e8567e18716a7a65898292aece1aa30296e))
* **deps:** update all patch/pin/digest updates ([#26](https://github.com/BlackDark/spesen/issues/26)) ([90eb206](https://github.com/BlackDark/spesen/commit/90eb2064089097fb1fe09fe8df5a215911b1c72d))
* **web:** show trip notes on the trip detail view ([#49](https://github.com/BlackDark/spesen/issues/49)) ([3a135c4](https://github.com/BlackDark/spesen/commit/3a135c485f8296f016ee7d924db6d99d97122d0b))


### Refactoring

* **web:** enter total distance directly in journeys ([#48](https://github.com/BlackDark/spesen/issues/48)) ([25ec9e6](https://github.com/BlackDark/spesen/commit/25ec9e65399743281ec67eebbd30a1267725e810))


### Documentation

* configure agent triage skill (issue tracker, labels, domain docs) ([#33](https://github.com/BlackDark/spesen/issues/33)) ([c705bbc](https://github.com/BlackDark/spesen/commit/c705bbc55f50d7077426aab2e6d49faea2cfc29e))
* glossary in domain-modeling format, ADRs, consolidated docs ([#36](https://github.com/BlackDark/spesen/issues/36)) ([a6af2bb](https://github.com/BlackDark/spesen/commit/a6af2bbd276e66e2eae6dcbc083d9f5394f1239b))
