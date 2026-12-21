---
status: accepted
date: 2026-10-19
---
# Export one PDF with every receipt page, plus an evidence ZIP

A submitted claim yields one Typst-rendered PDF containing the summary, calculation details and all numbered receipt pages, plus a ZIP with the PDF, originals, JSON/CSV and a SHA-256 manifest. This supersedes the earlier reduced scope in which the PDF only referred to evidence in the ZIP, because the owner wants a single readable document for the employer. Typst was kept because it embeds receipt images and PDF pages and is a runtime binary in the image. PDF/A remains an extension.

## Amendment 2026-12-21: summary PDF without receipt pages

Document-reading tools such as DATEV treat one PDF as one document and took the invoice number, date and amount from an appended receipt page, because embedded receipt PDFs keep their text. Each version therefore also gets a summary PDF: the same template without receipt pages. The full PDF stays the single readable document for people; the summary is the one to hand to accounting software, with the receipts as separate files from the ZIP. Versions submitted earlier keep their files and have no summary.
