# Graph Report - goSplit  (2027-01-03)

## Corpus Check
- 251 files · ~260,700 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 8 file(s) not represented in the graph (top: (none) 6, .example 1, .webmanifest 1)

## Summary
- 2707 nodes · 12586 edges · 144 communities (95 shown, 49 thin omitted)
- Extraction: 82% EXTRACTED · 18% INFERRED · 0% AMBIGUOUS · INFERRED: 2269 edges (avg confidence: 0.85)
- Token cost: 476,098 input · 0 output

## Graph Freshness
- Built from commit: `3d657e60`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- helpers.go
- newTestService
- idiomorph-ext.min.js
- NewManager
- Base Layout
- Load
- .handleExpenseMovePage
- .dumpTable
- openTestStore
- provider_test.go
- ExpenseRecurrence
- configuration.md
- Data model
- .handleGroupSettlePage
- Group Detail Page
- crypto_test.go
- time.Duration
- DecodeColumn
- database/sql query layer (as-built)
- dev.sh
- net/http.Handler
- New
- currency/zz_coverage_test.go
- Catalog
- index.go
- context.Context
- convert.js
- .render
- Build, Verify, Test Command Policy
- graphify Knowledge Graph Workflow
- balance_view (derived balances)
- dev.sh / dev.ps1 task runners
- Method
- Auth (magic-link + password)
- SQLite default (no DB container)
- serveFakeSMTP
- Currency conversion (pluggable providers)
- dev.ps1
- Features
- Expense
- Transaction
- expense_form.js
- index_test.go
- tripHarness
- .CreateGroup
- adminHarness
- with
- Service
- covfilter/main.go
- .render
- GoSplit UI Icon Sprite Sheet
- push.js
- Golden Scenario regression fixture
- countRows
- .vd
- harness
- gosplit/main.go
- Config
- bank.js
- GoSplit App Icon
- newTestRunner
- runPathsCLI
- Development
- recovery_test.go
- httpapp/split_inputs_test.go
- sw.js
- Architecture
- .Router
- web/theme_test.go
- env
- BackupSchedule
- pathsCfg
- categoryFixture
- countOf
- userByEmail
- run
- jobs
- covPair
- web/zz_coverage_test.go
- New
- htmx.min.js
- github.com/hafio/gosplit
- JobTracker
- crypto.go
- Configuration
- Deployment
- filesOnly
- Backup and restore
- rewire_test.go
- extractToken
- render_fragment_test.go
- image
- .handleExpenseMovePage
- Bundle
- PlaidProvider
- Simplify
- tag.yml
- nullInt
- PruneOldArchives
- summaryHarness
- steps
- Filter Bar Partial
- Filtered activity feed
- Bank sync (Plaid)
- chi router
- Debt simplification (min-cash-flow)
- Expenses
- Expense/activity filtering
- Friends
- Go 1.26+
- go:embed templates + assets
- Groups
- Hand-rolled sessions (argon2id, CSRF, secure cookies)
- Hand-written CSS (as-built)
- stdlib html/template views (as-built)
- htmx progressive enhancement
- Localization (i18n JSON catalogs)
- Money as int64 minor units
- Move expenses between groups
- Installable PWA
- Recurring expenses (cron)
- Scheduler (DB leader lock)
- Settlements / settle-up
- Split engine (internal/split)
- Splitwise import
- Web Push notifications (VAPID)
- binaries
- i18n_test.go
- Open
- newOverrideFixture
- SMTPMailer
- NoneProvider
- covErrRates
- countingRates
- fakeRates
- TestPollableCoversListPagesOnly
- body
- LogMailer
- Validated
- .serveAsset
- push/push_test.go
- ownerOf
- covFailMailer

## God Nodes (most connected - your core abstractions)
1. `body()` - 194 edges
2. `Server` - 144 edges
3. `newHarness()` - 134 edges
4. `Store` - 112 edges
5. `newTestService()` - 101 edges
6. `ctxTimeout()` - 72 edges
7. `Expense` - 65 edges
8. `openTestStore()` - 61 edges
9. `User` - 60 edges
10. `covUser()` - 59 edges

## Surprising Connections (you probably didn't know these)
- `Notifications are a record, not a view` --references--> `ViewData`  [INFERRED]
  docs/architecture.md → internal/web/view.go
- `How settings are read` --references--> `f()`  [INFERRED]
  docs/configuration.md → internal/web/assets/idiomorph-ext.min.js
- `How settings are read` --references--> `F()`  [INFERRED]
  docs/configuration.md → internal/web/assets/htmx.min.js
- `The group summary is a second derivation` --references--> `Mismatches()`  [INFERRED]
  docs/architecture.md → internal/balance/summary.go
- `The group summary is a second derivation` --references--> `Summarize()`  [INFERRED]
  docs/architecture.md → internal/balance/summary.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Templates Composed Into Base Layout** — internal_web_templates_layout_base_layout, internal_web_templates_groups_page, internal_web_templates_import_page, internal_web_templates_login_page, internal_web_templates_message_page, internal_web_templates_profile_page, internal_web_templates_recurring_page, internal_web_templates_register_page, internal_web_templates_reset_page [EXTRACTED 1.00]
- **Friend balance and settlement flow** — internal_web_templates_friend_page, internal_web_templates_convert_page, internal_web_templates_balances_page, internal_web_templates_route_friend_convert, internal_web_templates_route_friend_settle [INFERRED 0.75]
- **Authentication Form Screens** — internal_web_templates_login_page, internal_web_templates_register_page, internal_web_templates_reset_page [INFERRED 0.85]
- **Base layout content-block pattern** — internal_web_templates_activity_page, internal_web_templates_admin_page, internal_web_templates_balances_page, internal_web_templates_bank_page, internal_web_templates_convert_page, internal_web_templates_expense_detail_page, internal_web_templates_expense_form_page, internal_web_templates_forgot_page, internal_web_templates_friend_page, internal_web_templates_friends_page, internal_web_templates_group_page [INFERRED 0.85]
- **Expense lifecycle flow** — internal_web_templates_expense_form_page, internal_web_templates_expense_detail_page, internal_web_templates_route_expense_new, internal_web_templates_route_expense_move, internal_web_templates_route_expense_delete [INFERRED 0.85]

## Communities (144 total, 49 thin omitted)

### Community 0 - "helpers.go"
Cohesion: 0.14
Nodes (11): safeNext(), TestSafeNextRefusesOffSiteTargets(), avatarColor(), currencyCodes(), firstAlnum(), initials(), methodGlyph(), TestAvatarColorStableAndInRange() (+3 more)

### Community 1 - "newTestService"
Cohesion: 0.06
Nodes (61): TestAdminCreateUser(), TestAdminSetPasswordRevokesSessions(), TestArchiveNothing(), TestPickCategory(), TestCreateConversionExact(), TestCreateConversionExactDatesABlankDateToday(), TestDeleteExpenseRejectsStaleVersion(), TestAddFriendToGroup() (+53 more)

### Community 2 - "idiomorph-ext.min.js"
Cohesion: 0.28
Nodes (15): a(), c(), d(), e(), f(), h(), i(), l() (+7 more)

### Community 3 - "NewManager"
Cohesion: 0.17
Nodes (26): CSRFFrom(), NewManager(), UserFrom(), RandomToken(), TestRandomTokenUnique(), covNewUser(), covOKHandler(), covOpenStore() (+18 more)

### Community 4 - "Base Layout"
Cohesion: 0.08
Nodes (40): Balance, Group, Groups Page, Route GET /groups/{id} (Group Detail), Route POST /groups/create, Splitwise Import Page, Route POST /import/splitwise, Base Layout (+32 more)

### Community 5 - "Load"
Cohesion: 0.07
Nodes (33): sanitizeErr(), TestSanitizeErr(), TestSanitizeErrTruncates(), backupEnv(), TestBackupCronAccepted(), TestBackupCronInvalidFailsLoud(), TestBackupCronWithoutDirFailsLoud(), TestBackupDefaults() (+25 more)

### Community 6 - ".handleExpenseMovePage"
Cohesion: 0.10
Nodes (21): fieldError, fieldErrorf(), fieldErrorsFor(), formVersion(), parseExpenseInput(), parseSettlementInput(), TestFieldErrorsFor(), TestFormVersionFailsClosed() (+13 more)

### Community 7 - ".dumpTable"
Cohesion: 0.23
Nodes (6): queryer, readMigrationVersions(), writeTarFile(), safeUploadRel(), TestSafeUploadRelAcceptsOrdinaryPaths(), TestSafeUploadRelRejectsUnencodablePaths()

### Community 8 - "openTestStore"
Cohesion: 0.04
Nodes (103): inspectDir(), probeDir(), TestInspectDirEmptyPath(), TestInspectDirMissing(), TestInspectDirMissingUnderAnUnwritableParent(), TestInspectDirNotADirectory(), TestInspectDirUnwritable(), TestInspectDirWritable() (+95 more)

### Community 9 - "provider_test.go"
Cohesion: 0.26
Nodes (12): roundTripFunc, New(), jsonResp(), plaidStub(), TestBaseURL(), TestCreateLinkToken(), TestExchangePublicToken(), TestFetchTransactions() (+4 more)

### Community 10 - "ExpenseRecurrence"
Cohesion: 0.36
Nodes (3): toISO(), ExpenseRecurrence, scanRecurrence()

### Community 11 - "configuration.md"
Cohesion: 0.41
Nodes (6): app service, splitpro-data volume, All pages, GoSplit documentation, Start here, SplitPro (Go rebuild)

### Community 12 - "Data model"
Cohesion: 0.15
Nodes (13): Balances are derived, never stored, Collapsing history, Data model, Netting entries, Notifications are a record, not a view, Optimistic concurrency on expenses, Split inputs are kept only for the edit form, The category list governs input, not data (+5 more)

### Community 13 - ".handleGroupSettlePage"
Cohesion: 0.22
Nodes (9): nameCache, settlementRow, summaryCard, summaryCategory, summaryPerson, TestPercentOf(), groupSettleSuggestion(), percentOf() (+1 more)

### Community 14 - "Group Detail Page"
Cohesion: 0.08
Nodes (44): Activity Item Entity, Activity Page, Admin Users Page, Balance Entity, Balances Page, Bank Link Client Script, Bank Transactions Page, Bank Transaction Entity (+36 more)

### Community 15 - "crypto_test.go"
Cohesion: 0.22
Nodes (22): frameAt(), open(), seal(), TestDuplicatedFrameFails(), TestEmptyPayloadStillTerminates(), TestFingerprintDistinguishesSecrets(), TestFingerprintDoesNotRevealSealKey(), TestFingerprintIsStable() (+14 more)

### Community 16 - "time.Duration"
Cohesion: 0.25
Nodes (5): acquireWithRenewal(), FromNow(), NewNanoID(), TestCovIDGenerators(), Scheduler

### Community 17 - "DecodeColumn"
Cohesion: 0.12
Nodes (16): Column, ColumnKind, DecodeColumn(), isJSONNull(), isJSONSpace(), ScanDest(), TestDecodeBoolBindsPerEngine(), TestDecodeColumnRejectsBareNumber() (+8 more)

### Community 19 - "dev.sh"
Cohesion: 0.16
Nodes (26): c(), docker_linux(), expand(), finish(), host_arch(), host_os(), log_begin(), NO_COLOR (+18 more)

### Community 20 - "net/http.Handler"
Cohesion: 0.15
Nodes (8): Manager, extendDeadlines(), maxUploadBytes(), privateResponses(), isRestorePoll(), isSafeMethod(), cacheControl(), requestLogger()

### Community 21 - "New"
Cohesion: 0.20
Nodes (9): parseLogLevel(), run(), New(), Mailer, New(), TestNewLogMailerWhenSMTPUnset(), TestNewSMTPMailerWhenHostSet(), New() (+1 more)

### Community 22 - "currency/zz_coverage_test.go"
Cohesion: 0.12
Nodes (24): covRoundTripFunc, FrankfurterProvider, OpenExchangeRatesProvider, defaultClient(), NewProvider(), covClient(), covJSONResp(), TestFrankfurterRateMalformedJSON() (+16 more)

### Community 23 - "Catalog"
Cohesion: 0.11
Nodes (21): Catalog, Edit, Item, categoryRow, Builtin(), clean(), indexOf(), Key() (+13 more)

### Community 24 - "index.go"
Cohesion: 0.14
Nodes (19): countingReader, Entry, EntryKind, Index, Limits, Opener, Table, NewOpenReader() (+11 more)

### Community 25 - "context.Context"
Cohesion: 0.07
Nodes (10): HashPassword(), TestHashPassword_Empty(), TestHashVerifyRoundTrip(), TestVerifyPassword_InvalidHash(), VerifyPassword(), nowISO(), scanNotification(), PushSubscription (+2 more)

### Community 26 - "convert.js"
Cohesion: 0.37
Nodes (13): dec(), fetchRate(), fmt(), labels(), num(), recomputeTo(), setSrc(), setValue() (+5 more)

### Community 27 - ".render"
Cohesion: 0.11
Nodes (16): expenseRow, monthGroup, notificationRow, TestFeedDateParts(), TestGroupByMonth(), applyFeedLimit(), dateOnly(), feedDateParts() (+8 more)

### Community 32 - "Method"
Cohesion: 0.06
Nodes (47): formatValue(), lineForMethod(), orZero(), prefillStored(), rebalanceToTarget(), sumTarget(), valueForMethod(), TestPrefillStoredKeepsCompleteSet() (+39 more)

### Community 37 - "dev.ps1"
Cohesion: 0.18
Nodes (18): Get-Log(), Get-Now(), Invoke-Logged(), Build-Image(), Ok(), Task-build(), Task-cov(), Task-down() (+10 more)

### Community 38 - "Features"
Cohesion: 0.10
Nodes (20): Admin console, Balances and activity, Bank sync (optional), Collapsing history, Currency conversion, Expenses, Features, Filtering (+12 more)

### Community 39 - "Expense"
Cohesion: 0.06
Nodes (31): expenseDetailView, participantView, prefillDerived(), prefillEdit(), buildHistoricalCSV(), dateOnly(), sortedInt64Keys(), sortedStrKeys() (+23 more)

### Community 40 - "Transaction"
Cohesion: 0.10
Nodes (5): Disabled, Provider, Transaction, bankData, covBank

### Community 41 - "expense_form.js"
Cohesion: 0.44
Nodes (9): amountMinor(), currentMethod(), decimals(), fmt(), renderPreview(), symbol(), wire(), wireOnce() (+1 more)

### Community 42 - "index_test.go"
Cohesion: 0.25
Nodes (29): craftEntry, ReadHeader(), tablePartName(), b64(), assertNothingOutside(), baselineEntries(), baselineManifest(), craftArchive() (+21 more)

### Community 43 - "tripHarness"
Cohesion: 0.10
Nodes (35): TestAdminActivityFilters(), TestAdminActivityShowAllKeepsFilters(), TestBuildRowsViewerZeroIsNeutral(), TestBalancesNoteOnlyWithBalances(), settlementPath(), TestEditSettlementGroupMoveNeedsAck(), TestEditSettlementHidesFixedFieldPickers(), TestEditSettlementKeepsZeroDecimalCurrency() (+27 more)

### Community 44 - ".CreateGroup"
Cohesion: 0.16
Nodes (11): Roles are a free-text column, buildAmounts(), generateGolden(), mod(), seedGolden(), sharesFor(), TestNotificationDBErrors(), orDefault() (+3 more)

### Community 45 - "adminHarness"
Cohesion: 0.09
Nodes (25): adminHarness(), harness, tableCounts(), TestAdminPageLinksToBackup(), TestBackupDownloadLinkNotBoosted(), TestBackupDownloadRejectsHostileNames(), TestBackupDownloadServesArchive(), TestBackupGenerateAndDownloadRoundTrip() (+17 more)

### Community 46 - "with"
Cohesion: 0.07
Nodes (30): with, build-args, cache-from, cache-to, context, exit-code, fetch-depth, file (+22 more)

### Community 47 - "Service"
Cohesion: 0.07
Nodes (11): Provider, nullStr(), swGet(), nullableString(), Notification, User, ValidRole(), scanUser() (+3 more)

### Community 48 - "covfilter/main.go"
Cohesion: 0.13
Nodes (26): block, marker, pos, span, unit, applyMarkers(), directive(), main() (+18 more)

### Community 49 - ".render"
Cohesion: 0.19
Nodes (3): friendRow, absInt64(), friendSettlePrefill()

### Community 50 - "GoSplit UI Icon Sprite Sheet"
Cohesion: 0.40
Nodes (5): Expense & Money Icons (banknote, wallet), Group & Member Icons (users, user-plus), GoSplit UI Icon Sprite Sheet, Recurring Expense Icon (repeat), Settings / Filter Icon (sliders)

### Community 51 - "push.js"
Cohesion: 0.57
Nodes (6): b64ToUint8(), csrf(), enable(), test(), wire(), wireOnce()

### Community 53 - "countRows"
Cohesion: 0.15
Nodes (16): TestIsAdminFailsClosed(), countRows(), mkExp(), netByUser(), TestArchiveCSVNoteFormat(), TestArchiveDirectPreservesNet(), TestArchiveGroupPreservesNet(), TestArchiveMultiCurrency() (+8 more)

### Community 54 - ".vd"
Cohesion: 0.21
Nodes (5): navSlug(), htmlHeaders(), setServerTiming(), Renderer, ViewData

### Community 55 - "harness"
Cohesion: 0.20
Nodes (7): harness, TestCSRFRejected(), TestFullFlow(), TestHealth(), TestLoginRequiredRedirect(), TestPageNoStoreHeaders(), TestStaticCacheHeaders()

### Community 56 - "gosplit/main.go"
Cohesion: 0.16
Nodes (13): ctxKey, balanceRow, bankTxRow, collapseView, filterOpt, recurrenceRow, templateOption, TestLogMailerSend() (+5 more)

### Community 57 - "Config"
Cohesion: 0.19
Nodes (24): cliContext(), loadCLIConfig(), runBackupCLI(), runRestoreCLI(), addUser(), archivesIn(), cliBackup(), cliEnv() (+16 more)

### Community 58 - "bank.js"
Cohesion: 0.83
Nodes (3): connect(), csrf(), wire()

### Community 59 - "GoSplit App Icon"
Cohesion: 0.67
Nodes (3): GoSplit App Icon, GoSplit Brand Identity, Split and Sharing Visual Metaphor

### Community 60 - "newTestRunner"
Cohesion: 0.06
Nodes (72): CheckAutoRestore(), findAutoRestoreArchive(), orDashStr(), addCarol(), autoRestoreFixture(), mustGlob(), safetyDumps(), TestCheckAutoRestoreFailuresAbortTheBoot() (+64 more)

### Community 61 - "runPathsCLI"
Cohesion: 0.10
Nodes (22): humanBytes(), orDash(), printManifest(), runBackupCommand(), runInspectCLI(), TestHumanBytes(), TestInspectRejectsNonArchive(), TestOrDash() (+14 more)

### Community 62 - "Development"
Cohesion: 0.11
Nodes (18): Adding a configuration setting, Adding a fragment region, Adding a locale, Adding a page, Adding a table, Conventions, Cutting a release, Dev scripts (+10 more)

### Community 63 - "recovery_test.go"
Cohesion: 0.37
Nodes (14): dirExists(), RecoverIncompleteSwap(), marker(), swapFixture(), TestRecoverCleanupOnlyCrash(), TestRecoverIsIdempotent(), TestRecoverMidSwapCrash(), TestRecoverMidSwapCrashWithoutStaging() (+6 more)

### Community 64 - "httpapp/split_inputs_test.go"
Cohesion: 0.15
Nodes (23): seedDirectExpense(), TestEditCrossGroupRequiresAck(), TestEditPagePrefillNoAck(), TestEditPageRetargetResetsToEqual(), TestEditPercentagePrefillSumsTo100(), TestEditSameGroupNoAckHTTP(), TestMoveKeepsRecord(), deletedCount() (+15 more)

### Community 66 - "Architecture"
Cohesion: 0.11
Nodes (18): Architecture, Background jobs, Backup archives, Client behaviour, Decisions worth keeping, Fragments, Freshness, Internationalisation (+10 more)

### Community 67 - ".Router"
Cohesion: 0.12
Nodes (6): archiveInfo, Server, writeJobJSON(), atoi64(), ctxTimeout(), isBackgroundRequest()

### Community 68 - "web/theme_test.go"
Cohesion: 0.29
Nodes (8): TestDefaultThemeIsValid(), TestThemeHex(), TestThemesComplete(), TestValidTheme(), themeHex(), Themes(), ValidTheme(), Theme

### Community 69 - "env"
Cohesion: 0.17
Nodes (13): env, BUILD_TARGETS, DOCKERFILE, GH_TOKEN, NO_COLOR, PLATFORMS, REF, SHIP_IMAGE (+5 more)

### Community 70 - "BackupSchedule"
Cohesion: 0.33
Nodes (4): TestBackupScheduleParserMatchesRecurrences(), TestSameDir(), BackupSchedule(), sameDir()

### Community 71 - "pathsCfg"
Cohesion: 0.26
Nodes (13): prepareBoot(), prepareDataDirs(), collectDirStatuses(), pathsCfg(), TestCollectDirStatusesCoversEverySetting(), TestCollectDirStatusesOmitsDatabaseDirForPostgres(), TestCollectDirStatusesReportsUnsetAutoRestore(), TestPrepareBootCreatesTheDirectories() (+5 more)

### Community 72 - "categoryFixture"
Cohesion: 0.67
Nodes (4): categoryFixture(), TestRemoveCategory(), TestRenameCategoryChoice(), wantCategory()

### Community 73 - "countOf"
Cohesion: 0.23
Nodes (13): pickerOption(), TestAdminCategoriesRequiresAdmin(), TestAdminManagesCategories(), TestExpenseCategoryMustBeListed(), wantPage(), TestDeletingAConversionLegDeletesBoth(), countOf(), groupFlags() (+5 more)

### Community 74 - "userByEmail"
Cohesion: 0.21
Nodes (15): limitedHarness(), TestAdminConsoleLimitedRole(), TestLimitedCannotCreateGroup(), TestLimitedPagesHideGroupCreationAndImport(), reread(), seedNotification(), TestBellBadgeAppearsOnEveryPage(), TestNotificationBadgeAndMenuFragments() (+7 more)

### Community 75 - "run"
Cohesion: 0.29
Nodes (7): TestWantsBackup(), TestWantsBackupAndVersionAreDisjoint(), wantsBackup(), main(), TestVersionDefault(), TestWantsVersion(), wantsVersion()

### Community 76 - "jobs"
Cohesion: 0.15
Nodes (13): needs, uses, jobs, gates, plan, release, ship_binaries, ship_image (+5 more)

### Community 77 - "covPair"
Cohesion: 0.16
Nodes (21): covInput(), covNotif(), covNotifications(), covOptInEmail(), covPair(), covUserMap(), pushSink(), TestNotifyAddExpenseRecordsForOthersOnly() (+13 more)

### Community 78 - "web/zz_coverage_test.go"
Cohesion: 0.23
Nodes (11): csvRows(), covRenderer(), TestCovAssetsHandlerCacheControl(), TestCovCSVRows(), TestCovFuncsAbs64(), TestCovFuncsDict(), TestCovRendererLanguages(), TestCovRendererT() (+3 more)

### Community 79 - "New"
Cohesion: 0.30
Nodes (15): archiveCount(), newBackupSchedService(), TestMaybeBackupNotYetDue(), TestNewWithCronSchedulesNextRun(), TestNewWithInvalidCronDisablesBackupsWithoutPanicking(), TestNewWithoutCronDisablesBackups(), TestScheduledBackupDoesNotBlockTick(), TestScheduledBackupHandlesDumpFailure() (+7 more)

### Community 80 - "htmx.min.js"
Cohesion: 0.08
Nodes (103): a(), Ae(), an(), at(), B(), Be(), bn(), bt() (+95 more)

### Community 82 - "JobTracker"
Cohesion: 0.10
Nodes (13): JobState, pending, TableStat, Manifest, Runner, decodeManifest(), JobStatus, JobTracker (+5 more)

### Community 83 - "crypto.go"
Cohesion: 0.10
Nodes (14): Keyring, openReader, sealWriter, WriteHeader(), expand(), newAEAD(), NewKeyring(), NewNoncePrefix() (+6 more)

### Community 84 - "Configuration"
Cohesion: 0.13
Nodes (15): Accounts and features, Backup and restore, Bank sync (Plaid, optional), Configuration, Core, Currency rates, Database, Email (SMTP) (+7 more)

### Community 85 - "Deployment"
Cohesion: 0.13
Nodes (15): Bind mounts must be owned by 65532, Choosing an engine, Deployment, Docker Compose, First admin, Health check, Mail, Monitoring and logs (+7 more)

### Community 87 - "Backup and restore"
Cohesion: 0.10
Nodes (20): Archives are secrets, Backup and restore, Check first, Four ways to make a backup, From the admin page, From the command line, Housekeeping, Inspecting an archive (+12 more)

### Community 88 - "rewire_test.go"
Cohesion: 0.09
Nodes (49): CategorySpend, Entry, pairKey, PersonSpend, Row, Shift, Summary, Pair (+41 more)

### Community 89 - "extractToken"
Cohesion: 0.24
Nodes (8): extractToken(), TestAdminAutoPromotionNeedsAVerifiedAddress(), TestForgotResetPassword(), TestMagicLinkFlow(), TestCovAuthErrorBranches(), TestCovAuthInactiveAndPromotion(), TestAdminMagicLinkForUser(), fakeMailer

### Community 90 - "render_fragment_test.go"
Cohesion: 0.24
Nodes (15): feedViewData(), TestFragmentForLookup(), TestFragmentMatchesRegionInFullPage(), TestFragmentRegistryIsValid(), TestFragmentVersionTracksContent(), TestRenderFailsWholeOnATemplateError(), TestRenderFragmentOmitsLayout(), TestRenderFragmentReportsTemplateFailure() (+7 more)

### Community 91 - "image"
Cohesion: 0.18
Nodes (11): permissions, if, needs, outputs, permissions, runs-on, image, ref (+3 more)

### Community 92 - ".handleExpenseMovePage"
Cohesion: 0.13
Nodes (12): candidate, currencyNet, groupListRow, groupRow, applySubmittedFields(), displayName(), hasGroup(), prefillFromForm() (+4 more)

### Community 93 - "Bundle"
Cohesion: 0.22
Nodes (6): TestNotificationKindsHaveLocaleEntries(), Bundle, Load(), parseAcceptLanguage(), parseQ(), TestTemplateKeysResolve()

### Community 95 - "Simplify"
Cohesion: 0.29
Nodes (6): Transfer, Simplify(), netAfter(), TestSimplify_GoldenUSDTransactionCount(), TestSimplify_PreservesNetAndSettles(), TestSimplify_TiesAreDeterministic()

### Community 96 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 97 - "nullInt"
Cohesion: 0.23
Nodes (11): EncodeColumn(), nullBool(), nullInt(), nullString(), TestDecodeColumnRoundTrip(), TestEncodeColumn(), TestEncodeColumnRejectsUnexpectedNull(), TestDeleteExpenseAuthorization() (+3 more)

### Community 98 - "PruneOldArchives"
Cohesion: 0.39
Nodes (9): PruneOldArchives(), lsNames(), TestPruneIgnoresOtherPrefixes(), TestPruneIgnoresUnrelatedFiles(), TestPruneKeepsEverythingWhenDisabled(), TestPruneKeepsNewest(), TestPruneMissingDirIsNotAnError(), TestPruneNoopWhenUnderRetention() (+1 more)

### Community 99 - "summaryHarness"
Cohesion: 0.48
Nodes (6): groupCards(), summaryHarness(), TestGroupSummary(), TestGroupSummaryCurrencyWithoutSpending(), TestGroupSummaryFlagsMismatch(), TestGroupSummarySurvivesSettlingAndCollapse()

### Community 100 - "steps"
Cohesion: 0.39
Nodes (9): steps, steps, steps, steps, id, if, name, run (+1 more)

### Community 127 - "binaries"
Cohesion: 0.25
Nodes (8): if, needs, runs-on, strategy, binaries, target, fail-fast, matrix

### Community 128 - "i18n_test.go"
Cohesion: 0.43
Nodes (7): firstOther(), load(), TestDetect(), TestLanguages(), TestNoOrphanTranslationKeys(), TestTranslate(), TestTranslatedKeysInEveryLocale()

### Community 129 - "Open"
Cohesion: 0.16
Nodes (15): Engine, TestSQLiteReadOnlyDSN(), TestSQLiteReadOnlyDSNIsUsable(), inPlaceholders(), prefixCols(), trimSpace(), connect(), Open() (+7 more)

### Community 130 - "newOverrideFixture"
Cohesion: 0.32
Nodes (6): newOverrideFixture(), TestAdminEditsAndDeletesAnyTransaction(), TestAdminGetsNoGroupLevelPowers(), TestAdminMoveSkipsOnlyTheActorCheck(), TestAdminSettlementEditSkipsOnlyTheActorCheck(), overrideFixture

### Community 131 - "SMTPMailer"
Cohesion: 0.33
Nodes (3): buildMessage(), TestBuildMessage(), SMTPMailer

### Community 137 - "body"
Cohesion: 0.04
Nodes (118): adminOutsiderHarness(), expenseByName(), TestAdminActivityListsEveryoneNeutrally(), TestAdminActivityRequiresAdmin(), TestAdminCannotAddToForeignGroup(), TestAdminDeleteReturnsToAdminFeed(), TestAdminEditsAnyonesExpenseUntouched(), TestAdminEditsDirectExpenseUntouched() (+110 more)

### Community 139 - "Validated"
Cohesion: 0.15
Nodes (9): ApplyOptions, batcher, Header, Report, Validated, opener, decodeB64(), LimitsFrom() (+1 more)

### Community 141 - "push/push_test.go"
Cohesion: 0.18
Nodes (12): Sender, New(), TestNewDisabled(), TestNewEnabledExplicitEmail(), TestNewEnabledFromEmailFallback(), TestSendDeliversAndReportsGone(), TestSendDisabledIsNoop(), TestSendEnabledDeliveryError() (+4 more)

## Knowledge Gaps
- **84 isolated node(s):** `Expense & Money Icons (banknote, wallet)`, `Group & Member Icons (users, user-plus)`, `Recurring Expense Icon (repeat)`, `Settings / Filter Icon (sliders)`, `NO_COLOR` (+79 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 353 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **49 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Architecture` connect `Architecture` to `configuration.md`, `Data model`?**
  _High betweenness centrality (0.147) - this node is a cross-community bridge._
- **Are the 184 inferred relationships involving `body()` (e.g. with `.stageRestore()` and `TestAdminActivityFilters()`) actually correct?**
  _`body()` has 184 INFERRED edges - model-reasoned connections that need verification._
- **What connects `Expense & Money Icons (banknote, wallet)`, `Group & Member Icons (users, user-plus)`, `Recurring Expense Icon (repeat)` to the rest of the system?**
  _84 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `helpers.go` be split into smaller, more focused modules?**
  _Cohesion score 0.14285714285714285 - nodes in this community are weakly interconnected._
- **Why does `Data model` connect `Data model` to `Architecture`, `.CreateGroup`?**
  _High betweenness centrality (0.121) - this node is a cross-community bridge._
- **Should `newTestService` be split into smaller, more focused modules?**
  _Cohesion score 0.060515873015873016 - nodes in this community are weakly interconnected._
- **Why does `Configuration` connect `Configuration` to `configuration.md`?**
  _High betweenness centrality (0.093) - this node is a cross-community bridge._