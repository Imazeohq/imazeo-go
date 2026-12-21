# Project API contract

[backend.json](backend.json) contains the context and project routes that accept `X-API-Key` and their referenced schemas. [contract-meta.json](contract-meta.json) records the SDK version, review date and SHA-256 of the UTF-8 snapshot with LF line endings.

To refresh, run `node scripts/sync-contract.mjs` from the repository root with the reviewed OpenAPI JSON path and review date in `YYYY-MM-DD` format as arguments. The script retains the project key scheme, removes duplicate header declarations and excludes unrelated schemas.

Review the changes against the server validators, including required fields, query controls, multipart encodings and response formats. Update the SDK, [contract tests](../contract_test.go) and [integration guide](../GUIDE.md) together. Run [module verification](../RELEASE.md#verify-the-module) after each refresh.
