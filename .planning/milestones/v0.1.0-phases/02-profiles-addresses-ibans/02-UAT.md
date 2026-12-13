---
status: complete
phase: 02-profiles-addresses-ibans
source: ROADMAP.md Phase 2 success criteria (built via /factory jobs 017-030; no SUMMARY.md files; MVP user-flow framing skipped by user decision, same as Phase 1)
started: 2026-12-12T14:33:46Z
updated: 2026-12-12T14:39:14.114Z
---

## Current Test

[testing complete]

## Tests

### 1. Profiles and countries
expected: ListProfiles (with filters), GetProfile, CreateProfile (optional caller id) and CloseProfile work against a test server, and ListCountries returns typed countries with open CountryRisk values. Personal and corporate profiles come back as ONE Profile type told apart by Kind (switch on ProfileKindPersonal / ProfileKindCorporate, default for new kinds); the onboarding forms are separate types (PersonalForm, CorporateForm). Judge whether that meets "distinct typed shapes". Evidence: TestListProfiles*, TestGetProfile* (incl. DecodesFixtures, LenientDecoding, NotFound), TestCreateProfile*, TestCloseProfile*, TestListCountries* all pass.
result: pass

### 2. Profile onboarding (KYC share, form, details, verifications, file upload)
expected: ShareProfileKYC sends the Sumsub token and never prints it (%v/%+v/logs); UpdateProfileForm submits PersonalForm/CorporateForm; UpdateProfileDetails passes details through as raw JSON and rejects invalid JSON before sending; UpdateProfileVerifications submits verifications; UploadFile sends a multipart POST /files from an io.Reader and returns a typed File. There is no separate "list verifications" call: a profile's verifications are read from GetProfile(...).Verifications. Evidence: TestShareProfileKYCRequestShape, TestSecretShareProfileKYC*, TestUpdateProfileForm*, TestUpdateProfileDetails* (incl. InvalidJSON), TestUpdateProfileVerificationsRequestShape, TestOnboarding*, TestUploadFile* all pass.
result: pass

### 3. Link and read addresses
expected: LinkAddressMessage builds the message to sign; LinkAddress sends the caller's signature and LinkAddressResult.Pending tells linked (201) from pending (202); ListAddresses (profile/chain filters) and GetAddress return typed Address values with chains. Evidence: TestLinkAddressMessage, TestLinkAddressStatus, TestLinkAddressRequestShape, TestLinkAddressBadRequest, TestListAddresses*, TestGetAddress* all pass; ExampleClient_LinkAddress and ExampleClient_ListAddresses compile.
result: pass

### 4. Request, read and move IBANs
expected: RequestIBAN returns an IBANRequestResult whose outcome tells created, pending (202) and not modified (304) apart, and is sent exactly once; ListIBANs / GetIBAN return typed IBANDetails (GetIBAN normalizes and escapes the IBAN); MoveIBAN sends PATCH /ibans/{iban} once and returns only an error. Evidence: TestRequestIBANStatus, TestRequestIBANNotModifiedSentOnce, TestRequestIBANRequestShape, TestListIBANs*, TestGetIBAN*, TestMoveIBAN* all pass.
result: pass

### 5. Balances, tokens and pending signatures
expected: GetBalances(ctx, chain, address, currencies...) filters by one or more currencies and returns typed AddressBalances; ListTokens returns currency, ticker, symbol, chain, contract address and decimals (accepts 18 and "18", fails on non-integer decimals); ListPendingSignatures returns PendingSignatures with the list and Monerium's Total count. Evidence: TestGetBalances*, TestListTokens* (incl. InvalidDecimals, MissingOrNullDecimals), TestListPendingSignatures* (incl. EmptyResult, NotFound) all pass; full suite: go test -race ./... ok (5.6s), 13 examples pass.
result: pass

## Summary

total: 5
passed: 5
issues: 0
pending: 0
skipped: 0
blocked: 0

## Gaps

[none yet]
