# Rate data

The foreign-rate CSVs hold the foreign travel allowances that the German Federal Ministry of Finance (BMF) publishes each year. They are embedded in the binary and seeded by `internal/rates`. Headers and country/city names are German, as in the BMF tables.

| File | Data rows | SHA-256 |
| --- | --- | --- |
| `foreign-rates-2024.csv` | 223 | `247420a44a3f39c1cc0c8921f4f6329b2ef1b69aaf1a5d5b4e31466361e58282` |
| `foreign-rates-2025.csv` | 224 | `700b132fb75fd173e3abe70d59f5cadb424aefa48a07d6b327181a087bd88694` |
| `foreign-rates-2026.csv` | 214 | `0440ffcae1682748416f1317b6652775b8ac694ce57a89c998a79b4b839d9a62` |

Columns: `jahr`, `land`, `ort`, `vma_24h_eur`, `vma_an_abreise_8h_eur`, `uebernachtung_ag_pauschal_eur`. Amounts are whole EUR, not cents. Empty `ort` denotes the country's general entry. `country-codes.csv` maps BMF names to ISO codes.

The values were extracted from the annual BMF foreign-travel letters of 2023-11-21 (2024), 2024-12-02 (2025) and 2025-12-05 (2026):

- [2024 letter, copy of the Bavarian State Tax Office](https://www.lfst.bayern.de/fileadmin/RESSOURCEN/INFORMATIONEN/Steuerinfos/Weitere_Themen/Auslandssachverhalte/Auslandsreisekosten-2024.pdf)
- [Official 2025 letter](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Lohnsteuer/2024-12-02-steuerliche-behandlung-reisekosten-2025.pdf?__blob=publicationFile) ([copy](https://www.lfst.bayern.de/fileadmin/RESSOURCEN/INFORMATIONEN/Steuerinfos/Weitere_Themen/Auslandssachverhalte/Auslandsreisekosten-2025.pdf))
- [Official 2026 guidance](https://lsth.bundesfinanzministerium.de/lsth/2026/B-Anhaenge/Anhang-25/I/inhalt.html) ([copy of the letter](https://www.ihk-muenchen.de/ihk/documents/Recht-Steuern/Steuerrecht/Einkommensteuer/2025-12-05-steuerliche-behandlung-reisekosten-2026.pdf))

Seeding and `import-rates` check the header, the year, that every country has an ISO code, that each country/city key is unique and that amounts are nonnegative whole EUR. An error names the row. Every stored rate keeps its source and revision; a missing year or location blocks the calculation. On 2026-12-16 every row was compared with the copies of the three letters linked above: all 661 rows match.

Domestic and mileage rates are not in these files. They are seeded in `internal/rates` and described in [CALCULATION_RULES.md](../docs/CALCULATION_RULES.md).

Annual CSVs encode amounts only. Country selection, supplied-meal reductions, lodging eligibility and special-itinerary rules still need application logic. Future official years are imported rather than guessed. Synthetic test rates live in `fixtures/` and must not enter the seed data.
