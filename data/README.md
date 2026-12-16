# Rate data

The foreign-rate CSVs hold the foreign travel allowances that the German Federal Ministry of Finance (BMF) publishes each year. They are embedded in the binary and seeded by `internal/rates`. Headers and country/city names are German, as in the BMF tables.

| File | Data rows | SHA-256 |
| --- | --- | --- |
| `foreign-rates-2024.csv` | 223 | `247420a44a3f39c1cc0c8921f4f6329b2ef1b69aaf1a5d5b4e31466361e58282` |
| `foreign-rates-2025.csv` | 224 | `700b132fb75fd173e3abe70d59f5cadb424aefa48a07d6b327181a087bd88694` |
| `foreign-rates-2026.csv` | 214 | `0440ffcae1682748416f1317b6652775b8ac694ce57a89c998a79b4b839d9a62` |
| `foreign-rates-2027.csv` (provisional) | 209 | `97f8155faaa1da4731e711e76b435a3c90067fd1273571b1a530cc20f993714b` |

Columns: `jahr`, `land`, `ort`, `vma_24h_eur`, `vma_an_abreise_8h_eur`, `uebernachtung_ag_pauschal_eur`. Amounts are whole EUR, not cents. Empty `ort` denotes the country's general entry. `country-codes.csv` maps BMF names to ISO codes.

## Where the rates come from

Use these sources, in this order. The BMF website often refuses automated requests; the copy of the Bavarian State Tax Office (LfSt) is the same letter.

| What | Where |
| --- | --- |
| Foreign rates: annual BMF letter "Steuerliche Behandlung von Reisekosten … bei beruflich und betrieblich veranlassten Auslandsreisen" | [LfSt page with the letters of all years](https://www.lfst.bayern.de/steuerinfos/weitere-themen/auslandssachverhalte) |
| Cross-check for foreign rates: federal travel rates (ARVVwV), usually published weeks before the BMF letter | [BVA page with the current and next year](https://www.bva.bund.de/DE/Services/Bundesbedienstete/Mobilitaet-Reisen/Dienstreisen/Rechtsgrundlagen_RK/rechtsgrundlagen_rk_node.html) |
| How the two relate, and the domestic meal rates | [§ 9(4a) EStG](https://www.gesetze-im-internet.de/estg/__9.html) |
| Countries and territories missing from the table | Introduction of the BMF letter; [§ 3 ARV](https://www.gesetze-im-internet.de/arv_1991/__3.html) |
| Mileage rates | [§ 5 BRKG](https://www.gesetze-im-internet.de/brkg_2005/__5.html) |

Blogs and tax-portal tables are not sources.

The bundled files come from the letters of 2023-11-21 ([2024](https://www.lfst.bayern.de/fileadmin/RESSOURCEN/INFORMATIONEN/Steuerinfos/Weitere_Themen/Auslandssachverhalte/Auslandsreisekosten-2024.pdf)), 2024-12-02 ([2025](https://www.lfst.bayern.de/fileadmin/RESSOURCEN/INFORMATIONEN/Steuerinfos/Weitere_Themen/Auslandssachverhalte/Auslandsreisekosten-2025.pdf)) and 2025-12-05 ([2026](https://www.lfst.bayern.de/fileadmin/RESSOURCEN/INFORMATIONEN/Steuerinfos/Weitere_Themen/Auslandssachverhalte/Auslandsreisekosten-2026.pdf)). On 2026-12-16 all 661 rows were compared with the letters and match.

### When the sources appear

| Rates for | ARVVwV dated | BMF letter dated |
| --- | --- | --- |
| 2023 | | 2022-11-23 |
| 2024 | | 2023-11-21 |
| 2025 | 2024-10-22 | 2024-12-02 |
| 2026 | 2025-10-22 | 2025-12-05 |
| 2027 | 2026-11-17 | not found on 2026-12-16 |

There is no fixed date. In the last two years the letter followed the ARVVwV by about six weeks; for 2027 that would be the end of December 2026. The BMF can also skip a year: the letter of 2020-12-03 covered 2021 and 2022.

### Provisional rates

`foreign-rates-2027.csv` is calculated from the [ARVVwV of 2026-11-17](https://www.bva.bund.de/SharedDocs/Downloads/DE/Bundesbedienstete/Mobilitaet-Reisen/RV_RK_TG_UK/Rechtsgrundlagen/Dienstreisen/arvvwv_2027_pdf.pdf?__blob=publicationFile&v=3) with the percentages of § 9(4a) EStG, so that trips from 2027-01-01 can be entered (owner decision). Trips that use these rates show a warning. The year is listed in `provisionalYears` in `internal/rates/rates.go`.

When the BMF letter is out ([#131](https://github.com/BlackDark/spesen/issues/131)):

1. Compare every row with the letter, correct the CSV and remove the year from `provisionalYears`.
2. Make `Seed` replace stored rates that still have the provisional source with a new revision. Today it keeps every year a database already has, so existing installations would stay on the provisional rates. Rates an administrator imported or overrode must survive.
3. Until that release, an operator can import the official CSV with `import-rates` ([OPERATIONS.md](../docs/OPERATIONS.md)).

Claims submitted before that keep the provisional rates in their snapshot.

### Adding a year

1. Download the BMF letter. Copy its table into `foreign-rates-<year>.csv` with the names the letter uses. Add new or changed country names to `country-codes.csv`. Read the PDF with a tool that understands tables, such as `pdfplumber`; plain text extraction mixes up the columns.
2. Compare every row with the ARVVwV of the same year. The full-day rate is 120 % and the partial-day rate 80 % of the "Auslandstagegeld", each rounded up to a whole euro; the lodging rate is the "Auslandsübernachtungsgeld". This holds for all 214 rows of 2026. The Vatican has its own row in the CSV and uses the rates for Rome.
3. Add the year to `foreignYears` in `internal/rates/rates.go`, and the file, row count, checksum and letter date to this document. Update the years in [OPERATIONS.md](../docs/OPERATIONS.md) and [SPECIFICATION.md](../docs/SPECIFICATION.md).

Rates calculated from the ARVVwV alone are provisional: the BMF sets the tax rates.

Comparison tables can show countries that no longer have a rate. The [2026 comparison of the University of Wuppertal](https://dez4.uni-wuppertal.de/fileadmin/Dez4/Dezernat4/4.1_Abwesenheiten_Reisekosten/4.1.2_Reisekosten/arvvwv_2026_mit_Gegen%C3%BCberstellung.pdf), for example, lists Afghanistan in grey, which means deleted from the list.

### Unlisted countries and territories

The BMF letter and § 3 ARV say: a country without a row uses Luxembourg's rate, an unlisted overseas territory the rate of its mother country. The letter also names countries that share a rate, such as Micronesia with the Philippines. `unlisted-countries.csv` lists the countries and territories that no bundled table contains and the country whose rate applies (`satz_wie_iso`). A country that only some years list, such as Libya, needs no row there: it uses Luxembourg's rate in the other years. Rule C08 in [CALCULATION_RULES.md](../docs/CALCULATION_RULES.md) describes the behavior.

When a new letter lists one of these countries for the first time, move it from `unlisted-countries.csv` to `country-codes.csv`. When its introduction changes which countries share a rate, update `satz_wie_iso`.

## Validation

Seeding and `import-rates` check the header, the year, that every country has an ISO code, that each country/city key is unique and that amounts are nonnegative whole EUR. An error names the row. Every stored rate keeps its source and revision; a missing year blocks the calculation.

Domestic and mileage rates are not in these files. They are seeded in `internal/rates` and described in [CALCULATION_RULES.md](../docs/CALCULATION_RULES.md).

Annual CSVs encode amounts only. Country selection, supplied-meal reductions, lodging eligibility and special-itinerary rules still need application logic. Never guess a future year or copy the previous one. Synthetic test rates live in `fixtures/` and must not enter the seed data.
