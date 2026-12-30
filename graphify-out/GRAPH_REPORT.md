# Graph Report - goSplit  (2026-12-30)

## Corpus Check
- 243 files · ~253,125 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 8 file(s) not represented in the graph (top: (none) 6, .example 1, .webmanifest 1)

## Summary
- 2646 nodes · 12106 edges · 144 communities (96 shown, 48 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 1985 edges (avg confidence: 0.85)
- Token cost: 476,098 input · 0 output

## Graph Freshness
- Built from commit: `38176481`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Server
- newTestService
- idiomorph-ext.min.js
- NewManager
- Base Layout
- testing.T
- .handleExpenseMovePage
- .Dump
- openTestStore
- provider_test.go
- ExpenseRecurrence
- configuration.md
- Group
- Format
- Group Detail Page
- crypto_test.go
- time.Duration
- DecodeColumn
- database/sql query layer (as-built)
- dev.sh
- helpers.go
- .queryExpenses
- currency/zz_coverage_test.go
- schema_test.go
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
- mail_test.go
- Currency conversion (pluggable providers)
- dev.ps1
- Features
- Expense
- Transaction
- expense_form.js
- index_test.go
- tripHarness
- ExpenseParticipant
- adminHarness
- with
- User
- covfilter/main.go
- jobs_test.go
- GoSplit UI Icon Sprite Sheet
- push.js
- Golden Scenario regression fixture
- countRows
- Renderer
- harness
- gosplit/main.go
- Config
- bank.js
- GoSplit App Icon
- newTestRunner
- .netGroup
- Development
- safeNext
- httpapp/split_inputs_test.go
- sw.js
- Architecture
- .Router
- web/theme_test.go
- env
- BackupSchedule
- Table
- Notification
- countOf
- userByEmail
- run
- jobs
- covPair
- LineFromInput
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
- covUserMap
- CheckAutoRestore
- PlaidProvider
- i18n.go
- tag.yml
- nullInt
- EnsureWritableDir
- Service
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
- Service
- Open
- newOverrideFixture
- SMTPMailer
- httpapp/zz_coverage3_test.go
- NoneProvider
- countingRates
- .buildBatches
- covErrRates
- body
- fakeRates
- Header
- LogMailer
- push/push_test.go
- ownerOf
- covFailMailer

## God Nodes (most connected - your core abstractions)
1. `body()` - 192 edges
2. `Server` - 137 edges
3. `newHarness()` - 134 edges
4. `Store` - 117 edges
5. `newTestService()` - 98 edges
6. `ctxTimeout()` - 70 edges
7. `Expense` - 63 edges
8. `User` - 60 edges
9. `openTestStore()` - 59 edges
10. `covUser()` - 59 edges

## Surprising Connections (you probably didn't know these)
- `How settings are read` --references--> `f()`  [INFERRED]
  docs/configuration.md → internal/web/assets/idiomorph-ext.min.js
- `How settings are read` --references--> `F()`  [INFERRED]
  docs/configuration.md → internal/web/assets/htmx.min.js
- `The group summary is a second derivation` --references--> `Summarize()`  [INFERRED]
  docs/architecture.md → internal/balance/summary.go
- `The group summary is a second derivation` --references--> `Mismatches()`  [INFERRED]
  docs/architecture.md → internal/balance/summary.go
- `app service` --conceptually_related_to--> `SplitPro (Go rebuild)`  [INFERRED]
  docker-compose.yml → README.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Templates Composed Into Base Layout** — internal_web_templates_layout_base_layout, internal_web_templates_groups_page, internal_web_templates_import_page, internal_web_templates_login_page, internal_web_templates_message_page, internal_web_templates_profile_page, internal_web_templates_recurring_page, internal_web_templates_register_page, internal_web_templates_reset_page [EXTRACTED 1.00]
- **Friend balance and settlement flow** — internal_web_templates_friend_page, internal_web_templates_convert_page, internal_web_templates_balances_page, internal_web_templates_route_friend_convert, internal_web_templates_route_friend_settle [INFERRED 0.75]
- **Authentication Form Screens** — internal_web_templates_login_page, internal_web_templates_register_page, internal_web_templates_reset_page [INFERRED 0.85]
- **Base layout content-block pattern** — internal_web_templates_activity_page, internal_web_templates_admin_page, internal_web_templates_balances_page, internal_web_templates_bank_page, internal_web_templates_convert_page, internal_web_templates_expense_detail_page, internal_web_templates_expense_form_page, internal_web_templates_forgot_page, internal_web_templates_friend_page, internal_web_templates_friends_page, internal_web_templates_group_page [INFERRED 0.85]
- **Expense lifecycle flow** — internal_web_templates_expense_form_page, internal_web_templates_expense_detail_page, internal_web_templates_route_expense_new, internal_web_templates_route_expense_move, internal_web_templates_route_expense_delete [INFERRED 0.85]

## Communities (144 total, 48 thin omitted)

### Community 0 - "Server"
Cohesion: 0.13
Nodes (5): archiveInfo, Server, writeJobJSON(), isBackgroundRequest(), navSlug()

### Community 1 - "newTestService"
Cohesion: 0.07
Nodes (52): TestAdminCreateUser(), TestAdminSetPasswordRevokesSessions(), TestArchiveNothing(), TestCreateConversionExact(), TestCreateConversionExactDatesABlankDateToday(), TestDeleteExpenseRejectsStaleVersion(), TestAddFriendToGroup(), TestToggleHiddenFriendKeepsTheOthers() (+44 more)

### Community 2 - "idiomorph-ext.min.js"
Cohesion: 0.28
Nodes (15): a(), c(), d(), e(), f(), h(), i(), l() (+7 more)

### Community 3 - "NewManager"
Cohesion: 0.08
Nodes (35): CSRFFrom(), NewManager(), UserFrom(), HashPassword(), RandomToken(), TestHashPassword_Empty(), TestHashVerifyRoundTrip(), TestRandomTokenUnique() (+27 more)

### Community 4 - "Base Layout"
Cohesion: 0.08
Nodes (40): Balance, Group, Groups Page, Route GET /groups/{id} (Group Detail), Route POST /groups/create, Splitwise Import Page, Route POST /import/splitwise, Base Layout (+32 more)

### Community 5 - "testing.T"
Cohesion: 0.04
Nodes (83): inspectDir(), probeDir(), TestInspectDirEmptyPath(), TestInspectDirMissing(), TestInspectDirMissingUnderAnUnwritableParent(), TestInspectDirNotADirectory(), TestInspectDirUnwritable(), TestInspectDirWritable() (+75 more)

### Community 6 - ".handleExpenseMovePage"
Cohesion: 0.15
Nodes (12): candidate, fieldError, fieldErrorf(), fieldErrorsFor(), formVersion(), parseExpenseInput(), parseSettlementInput(), prefillDerived() (+4 more)

### Community 7 - ".Dump"
Cohesion: 0.16
Nodes (9): queryer, WriteHeader(), b64(), Runner, readMigrationVersions(), writeTarFile(), TestHeaderRejectsAbsurdKDFParameters(), SweepStalePartials() (+1 more)

### Community 8 - "openTestStore"
Cohesion: 0.06
Nodes (60): amountPtr(), expenseNames(), nullGroup(), TestListAllActivity(), TestListAllGroupsAndCounts(), TestAppliedMigrationsMatchesEmbedded(), TestEmbeddedMigrationsAreSortedAndNamed(), TestUserNetByExpense() (+52 more)

### Community 9 - "provider_test.go"
Cohesion: 0.26
Nodes (12): roundTripFunc, New(), jsonResp(), plaidStub(), TestBaseURL(), TestCreateLinkToken(), TestExchangePublicToken(), TestFetchTransactions() (+4 more)

### Community 10 - "ExpenseRecurrence"
Cohesion: 0.18
Nodes (7): Service, Service, toISO(), todayISO(), TestGetRateWithoutADateRefreshesDaily(), ExpenseRecurrence, scanRecurrence()

### Community 11 - "configuration.md"
Cohesion: 0.41
Nodes (6): app service, splitpro-data volume, All pages, GoSplit documentation, Start here, SplitPro (Go rebuild)

### Community 12 - "Group"
Cohesion: 0.08
Nodes (21): Balances are derived, never stored, Collapsing history, Data model, Netting entries, Notifications are a record, not a view, Optimistic concurrency on expenses, Roles are a free-text column, Split inputs are kept only for the edit form (+13 more)

### Community 13 - "Format"
Cohesion: 0.16
Nodes (12): groupSettleSuggestion(), allDigits(), decimals(), Format(), FormatWithCode(), Parse(), pow10(), TestFormat() (+4 more)

### Community 14 - "Group Detail Page"
Cohesion: 0.08
Nodes (44): Activity Item Entity, Activity Page, Admin Users Page, Balance Entity, Balances Page, Bank Link Client Script, Bank Transactions Page, Bank Transaction Entity (+36 more)

### Community 15 - "crypto_test.go"
Cohesion: 0.20
Nodes (23): NewSealWriter(), frameAt(), open(), seal(), TestDuplicatedFrameFails(), TestEmptyPayloadStillTerminates(), TestFingerprintDistinguishesSecrets(), TestFingerprintDoesNotRevealSealKey() (+15 more)

### Community 16 - "time.Duration"
Cohesion: 0.19
Nodes (6): acquireWithRenewal(), FromNow(), NewNanoID(), TestCovIDGenerators(), Scheduler, Session

### Community 17 - "DecodeColumn"
Cohesion: 0.14
Nodes (16): Column, ColumnKind, DecodeColumn(), isJSONNull(), isJSONSpace(), ScanDest(), TestDecodeBoolBindsPerEngine(), TestDecodeColumnRejectsBareNumber() (+8 more)

### Community 19 - "dev.sh"
Cohesion: 0.16
Nodes (26): c(), docker_linux(), expand(), finish(), host_arch(), host_os(), log_begin(), NO_COLOR (+18 more)

### Community 20 - "helpers.go"
Cohesion: 0.19
Nodes (10): avatarColor(), categories(), categoryEmoji(), firstAlnum(), initials(), TestAvatarColorStableAndInRange(), TestCategoriesNonEmpty(), TestCategoryEmoji() (+2 more)

### Community 21 - ".queryExpenses"
Cohesion: 0.24
Nodes (5): BuildLikePattern(), scanExpense(), TestBuildLikePattern(), ExpenseFilter, GroupScope

### Community 22 - "currency/zz_coverage_test.go"
Cohesion: 0.24
Nodes (19): covRoundTripFunc, covClient(), covJSONResp(), TestFrankfurterRateMalformedJSON(), TestFrankfurterRateMissingRate(), TestFrankfurterRateStatusError(), TestFrankfurterRateSuccess(), TestFrankfurterRateTransportError() (+11 more)

### Community 23 - "schema_test.go"
Cohesion: 0.16
Nodes (17): SameMigrationSet(), DeleteOrder(), InsertOrder(), isBareIdent(), TableCount(), TestDeleteOrderIsExactReverse(), TestInsertOrderSatisfiesForeignKeys(), TestInsertOrderStartsWithUsers() (+9 more)

### Community 24 - "index.go"
Cohesion: 0.13
Nodes (23): countingReader, Entry, EntryKind, Index, Limits, Opener, opener, decodeManifest() (+15 more)

### Community 25 - "context.Context"
Cohesion: 0.09
Nodes (3): nowISO(), PushSubscription, Store

### Community 26 - "convert.js"
Cohesion: 0.37
Nodes (13): dec(), fetchRate(), fmt(), labels(), num(), recomputeTo(), setSrc(), setValue() (+5 more)

### Community 27 - ".render"
Cohesion: 0.09
Nodes (24): expenseDetailView, expenseRow, monthGroup, nameCache, notificationRow, participantView, settlementRow, summaryCard (+16 more)

### Community 32 - "Method"
Cohesion: 0.07
Nodes (43): formatValue(), lineForMethod(), orZero(), prefillStored(), rebalanceToTarget(), sumTarget(), valueForMethod(), TestPrefillStoredKeepsCompleteSet() (+35 more)

### Community 35 - "mail_test.go"
Cohesion: 0.18
Nodes (9): New(), serveFakeSMTP(), startTLSRelay(), TestLogMailerSend(), TestNewLogMailerWhenSMTPUnset(), TestNewSMTPMailerWhenHostSet(), TestSMTPMailerDialError(), TestSMTPMailerRefusesAnUntrustedRelay() (+1 more)

### Community 37 - "dev.ps1"
Cohesion: 0.18
Nodes (18): Get-Log(), Get-Now(), Invoke-Logged(), Build-Image(), Ok(), Task-build(), Task-cov(), Task-down() (+10 more)

### Community 38 - "Features"
Cohesion: 0.10
Nodes (20): Admin console, Balances and activity, Bank sync (optional), Collapsing history, Currency conversion, Expenses, Features, Filtering (+12 more)

### Community 39 - "Expense"
Cohesion: 0.16
Nodes (14): ExpenseInput, Service, SettlementInput, Immutable(), IsConversion(), lineIDs(), logAdminOverride(), movable() (+6 more)

### Community 40 - "Transaction"
Cohesion: 0.10
Nodes (6): Disabled, Provider, Transaction, Service, bankData, covBank

### Community 41 - "expense_form.js"
Cohesion: 0.44
Nodes (9): amountMinor(), currentMethod(), decimals(), fmt(), renderPreview(), symbol(), wire(), wireOnce() (+1 more)

### Community 42 - "index_test.go"
Cohesion: 0.28
Nodes (27): craftEntry, ReadHeader(), tablePartName(), assertNothingOutside(), baselineEntries(), baselineManifest(), craftArchive(), itoa() (+19 more)

### Community 43 - "tripHarness"
Cohesion: 0.08
Nodes (46): adminOutsiderHarness(), expenseByName(), TestAdminActivityFilters(), TestAdminActivityListsEveryoneNeutrally(), TestAdminActivityShowAllKeepsFilters(), TestAdminCannotAddToForeignGroup(), TestAdminDeleteReturnsToAdminFeed(), TestAdminEditsAnyonesExpenseUntouched() (+38 more)

### Community 44 - "ExpenseParticipant"
Cohesion: 0.16
Nodes (12): scanBalances(), inPlaceholders(), buildAmounts(), generateGolden(), mod(), sharesFor(), NewUUID(), ExpenseParticipant (+4 more)

### Community 45 - "adminHarness"
Cohesion: 0.10
Nodes (24): adminHarness(), harness, tableCounts(), TestAdminPageLinksToBackup(), TestBackupDownloadLinkNotBoosted(), TestBackupDownloadRejectsHostileNames(), TestBackupDownloadServesArchive(), TestBackupGenerateAndDownloadRoundTrip() (+16 more)

### Community 46 - "with"
Cohesion: 0.07
Nodes (30): with, build-args, cache-from, cache-to, context, exit-code, fetch-depth, file (+22 more)

### Community 47 - "User"
Cohesion: 0.13
Nodes (7): friendRow, absInt64(), displayName(), friendSettlePrefill(), User, scanUser(), CumulatedBalance

### Community 48 - "covfilter/main.go"
Cohesion: 0.13
Nodes (26): block, marker, pos, span, unit, applyMarkers(), directive(), main() (+18 more)

### Community 49 - "jobs_test.go"
Cohesion: 0.20
Nodes (17): NewJobTracker(), sanitizeErr(), TestDiscardAllPendingReleasesEverything(), TestDiscardPendingReleases(), TestJobTrackerLifecycle(), TestJobTrackerRecordsFailure(), TestJobTrackerUnknownToken(), TestPruneDropsExpiredJobsAndPending() (+9 more)

### Community 50 - "GoSplit UI Icon Sprite Sheet"
Cohesion: 0.40
Nodes (5): Expense & Money Icons (banknote, wallet), Group & Member Icons (users, user-plus), GoSplit UI Icon Sprite Sheet, Recurring Expense Icon (repeat), Settings / Filter Icon (sliders)

### Community 51 - "push.js"
Cohesion: 0.57
Nodes (6): b64ToUint8(), csrf(), enable(), test(), wire(), wireOnce()

### Community 53 - "countRows"
Cohesion: 0.14
Nodes (17): TestAdminGetsNoGroupLevelPowers(), TestIsAdminFailsClosed(), countRows(), mkExp(), netByUser(), TestArchiveCSVNoteFormat(), TestArchiveDirectPreservesNet(), TestArchiveGroupPreservesNet() (+9 more)

### Community 54 - "Renderer"
Cohesion: 0.15
Nodes (6): Manager, New(), Renderer, ViewData, htmlHeaders(), setServerTiming()

### Community 55 - "harness"
Cohesion: 0.15
Nodes (8): TestBackupRoutesRejectAnonymous(), harness, TestCSRFRejected(), TestFullFlow(), TestHealth(), TestLoginRequiredRedirect(), TestPageNoStoreHeaders(), TestStaticCacheHeaders()

### Community 56 - "gosplit/main.go"
Cohesion: 0.17
Nodes (11): ctxKey, balanceRow, bankTxRow, collapseView, filterOpt, recurrenceRow, templateOption, friendExport (+3 more)

### Community 57 - "Config"
Cohesion: 0.06
Nodes (73): cliContext(), humanBytes(), loadCLIConfig(), orDash(), printManifest(), runBackupCLI(), runBackupCommand(), runInspectCLI() (+65 more)

### Community 58 - "bank.js"
Cohesion: 0.83
Nodes (3): connect(), csrf(), wire()

### Community 59 - "GoSplit App Icon"
Cohesion: 0.67
Nodes (3): GoSplit App Icon, GoSplit Brand Identity, Split and Sharing Visual Metaphor

### Community 60 - "newTestRunner"
Cohesion: 0.22
Nodes (26): addCarol(), countRows(), exec(), newTestRunner(), newTestRunnerIn(), seedEverything(), seedUploads(), wipeAll() (+18 more)

### Community 61 - ".netGroup"
Cohesion: 0.27
Nodes (4): nullStr(), Service, Service, nullableString()

### Community 62 - "Development"
Cohesion: 0.11
Nodes (18): Adding a configuration setting, Adding a fragment region, Adding a locale, Adding a page, Adding a table, Conventions, Cutting a release, Dev scripts (+10 more)

### Community 64 - "httpapp/split_inputs_test.go"
Cohesion: 0.15
Nodes (23): seedDirectExpense(), TestEditCrossGroupRequiresAck(), TestEditPagePrefillNoAck(), TestEditPageRetargetResetsToEqual(), TestEditPercentagePrefillSumsTo100(), TestEditSameGroupNoAckHTTP(), TestMoveKeepsRecord(), deletedCount() (+15 more)

### Community 66 - "Architecture"
Cohesion: 0.11
Nodes (18): Architecture, Background jobs, Backup archives, Client behaviour, Decisions worth keeping, Fragments, Freshness, Internationalisation (+10 more)

### Community 67 - ".Router"
Cohesion: 0.11
Nodes (12): extendDeadlines(), maxUploadBytes(), applySubmittedFields(), entityHref(), sortedNets(), isRestorePoll(), isSafeMethod(), TestNotificationEntityHrefFallback() (+4 more)

### Community 68 - "web/theme_test.go"
Cohesion: 0.29
Nodes (8): TestDefaultThemeIsValid(), TestThemeHex(), TestThemesComplete(), TestValidTheme(), themeHex(), Themes(), ValidTheme(), Theme

### Community 69 - "env"
Cohesion: 0.17
Nodes (13): env, BUILD_TARGETS, DOCKERFILE, GH_TOKEN, NO_COLOR, PLATFORMS, REF, SHIP_IMAGE (+5 more)

### Community 70 - "BackupSchedule"
Cohesion: 0.33
Nodes (4): TestBackupScheduleParserMatchesRecurrences(), TestSameDir(), BackupSchedule(), sameDir()

### Community 71 - "Table"
Cohesion: 0.31
Nodes (5): batcher, Table, quoteIdent(), quoteIdents(), TestQuoteIdent()

### Community 72 - "Notification"
Cohesion: 0.28
Nodes (5): Service, notificationsFor(), TestNotificationsForSkipsActorAndEmpty(), Notification, scanNotification()

### Community 73 - "countOf"
Cohesion: 0.17
Nodes (16): TestAdminViewsAnyGroupReadOnly(), TestDeletingAConversionLegDeletesBoth(), countOf(), groupFlags(), outsiderHarness(), TestGroupActionsRejectOutsider(), TestGroupMembersHiddenFromOutsider(), groupCards() (+8 more)

### Community 74 - "userByEmail"
Cohesion: 0.21
Nodes (15): limitedHarness(), TestAdminConsoleLimitedRole(), TestLimitedCannotCreateGroup(), TestLimitedPagesHideGroupCreationAndImport(), reread(), seedNotification(), TestBellBadgeAppearsOnEveryPage(), TestNotificationBadgeAndMenuFragments() (+7 more)

### Community 75 - "run"
Cohesion: 0.20
Nodes (9): TestWantsBackup(), TestWantsBackupAndVersionAreDisjoint(), wantsBackup(), main(), parseLogLevel(), run(), TestVersionDefault(), TestWantsVersion() (+1 more)

### Community 76 - "jobs"
Cohesion: 0.15
Nodes (13): needs, uses, jobs, gates, plan, release, ship_binaries, ship_image (+5 more)

### Community 77 - "covPair"
Cohesion: 0.29
Nodes (11): covInput(), covNotifications(), covPair(), pushSink(), TestNotifyAddExpenseRecordsForOthersOnly(), TestNotifyDeletedExpenseKeepsItsNotification(), TestNotifyEmailIsOptIn(), TestNotifyEventKinds() (+3 more)

### Community 78 - "LineFromInput"
Cohesion: 0.21
Nodes (11): generatedFrom(), TestAddExpenseOmitsNonSplittingPayer(), TestAddExpenseRecordsTypedInputs(), TestGenerateOneCopiesWhenNoInputs(), TestGenerateOneReSplitsFromInputs(), TestRecordSplitInputsLogsFailure(), DecodeInputs(), LineFromInput() (+3 more)

### Community 79 - "New"
Cohesion: 0.30
Nodes (15): archiveCount(), newBackupSchedService(), TestMaybeBackupNotYetDue(), TestNewWithCronSchedulesNextRun(), TestNewWithInvalidCronDisablesBackupsWithoutPanicking(), TestNewWithoutCronDisablesBackups(), TestScheduledBackupDoesNotBlockTick(), TestScheduledBackupHandlesDumpFailure() (+7 more)

### Community 80 - "htmx.min.js"
Cohesion: 0.08
Nodes (103): a(), Ae(), an(), at(), B(), Be(), bn(), bt() (+95 more)

### Community 82 - "JobTracker"
Cohesion: 0.10
Nodes (13): ApplyOptions, JobState, pending, Report, TableStat, Validated, Manifest, JobStatus (+5 more)

### Community 83 - "crypto.go"
Cohesion: 0.10
Nodes (13): Keyring, openReader, sealWriter, expand(), newAEAD(), NewKeyring(), NewNoncePrefix(), NewOpenReader() (+5 more)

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
Cohesion: 0.07
Nodes (59): CategorySpend, Entry, pairKey, PersonSpend, Row, Shift, Summary, Transfer (+51 more)

### Community 89 - "extractToken"
Cohesion: 0.24
Nodes (8): extractToken(), TestAdminAutoPromotionNeedsAVerifiedAddress(), TestForgotResetPassword(), TestMagicLinkFlow(), TestCovAuthErrorBranches(), TestCovAuthInactiveAndPromotion(), TestAdminMagicLinkForUser(), fakeMailer

### Community 90 - "render_fragment_test.go"
Cohesion: 0.20
Nodes (17): feedViewData(), TestFragmentForLookup(), TestFragmentMatchesRegionInFullPage(), TestFragmentRegistryIsValid(), TestFragmentVersionTracksContent(), TestPollableCoversListPagesOnly(), TestRenderFailsWholeOnATemplateError(), TestRenderFragmentOmitsLayout() (+9 more)

### Community 91 - "image"
Cohesion: 0.18
Nodes (11): permissions, if, needs, outputs, permissions, runs-on, image, ref (+3 more)

### Community 92 - "covUserMap"
Cohesion: 0.31
Nodes (10): covNotif(), covOptInEmail(), covUserMap(), TestNotifyNothingDeliveredWithoutARow(), TestPushPrunesGoneSubscriptions(), TestShareLineBranches(), TestCovEmailNotifications(), TestCovPushGating() (+2 more)

### Community 93 - "CheckAutoRestore"
Cohesion: 0.20
Nodes (14): CheckAutoRestore(), findAutoRestoreArchive(), orDashStr(), autoRestoreFixture(), mustGlob(), safetyDumps(), TestCheckAutoRestoreFailuresAbortTheBoot(), TestCheckAutoRestoreLeavesItToTheLockHolder() (+6 more)

### Community 94 - "PlaidProvider"
Cohesion: 0.13
Nodes (7): PlaidProvider, FrankfurterProvider, OpenExchangeRatesProvider, defaultClient(), Service, swGet(), ImportResult

### Community 95 - "i18n.go"
Cohesion: 0.16
Nodes (13): TestNotificationKindsHaveLocaleEntries(), Bundle, Load(), parseAcceptLanguage(), parseQ(), firstOther(), load(), TestDetect() (+5 more)

### Community 96 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 97 - "nullInt"
Cohesion: 0.23
Nodes (11): EncodeColumn(), nullBool(), nullInt(), nullString(), TestDecodeColumnRoundTrip(), TestEncodeColumn(), TestEncodeColumnRejectsUnexpectedNull(), TestDeleteExpenseAuthorization() (+3 more)

### Community 98 - "EnsureWritableDir"
Cohesion: 0.20
Nodes (12): EnsureWritableDir(), probeWritable(), mustBePOSIXPermissions(), TestDumpToDirFailsFastOnUnwritableDir(), TestEnsureWritableDirAcceptsWritable(), TestEnsureWritableDirCreatesMissing(), TestEnsureWritableDirNamesEachSetting(), TestEnsureWritableDirRejectsEmpty() (+4 more)

### Community 99 - "Service"
Cohesion: 0.14
Nodes (11): Provider, NewProvider(), TestNewProviderSelection(), Mailer, newSchedService(), TestNew(), TestRunStopsOnCancel(), TestTickGeneratesOnlyAsLeader() (+3 more)

### Community 100 - "steps"
Cohesion: 0.39
Nodes (9): steps, steps, steps, steps, id, if, name, run (+1 more)

### Community 127 - "binaries"
Cohesion: 0.25
Nodes (8): if, needs, runs-on, strategy, binaries, target, fail-fast, matrix

### Community 129 - "Open"
Cohesion: 0.16
Nodes (14): Engine, TestSQLiteReadOnlyDSN(), TestSQLiteReadOnlyDSNIsUsable(), prefixCols(), trimSpace(), connect(), Open(), sqliteDir() (+6 more)

### Community 130 - "newOverrideFixture"
Cohesion: 0.38
Nodes (5): newOverrideFixture(), TestAdminEditsAndDeletesAnyTransaction(), TestAdminMoveSkipsOnlyTheActorCheck(), TestAdminSettlementEditSkipsOnlyTheActorCheck(), overrideFixture

### Community 131 - "SMTPMailer"
Cohesion: 0.33
Nodes (3): buildMessage(), TestBuildMessage(), SMTPMailer

### Community 132 - "httpapp/zz_coverage3_test.go"
Cohesion: 0.60
Nodes (3): covSeedBankTx(), TestCov3BankConvertRedirect(), TestCov3BankPageWithCachedTx()

### Community 135 - ".buildBatches"
Cohesion: 0.27
Nodes (5): buildHistoricalCSV(), dateOnly(), Service, sortedInt64Keys(), sortedStrKeys()

### Community 137 - "body"
Cohesion: 0.05
Nodes (98): TestAdminActivityRequiresAdmin(), TestServiceWorkerSkipsPrivateResponses(), TestMemberAdminKeepsGroupControls(), TestAdminCreateUser(), TestAdminRequiresAdmin(), TestAdminSetPasswordRevokesTargetSession(), TestAdminUserManagement(), TestExpenseNoteAndCollapse() (+90 more)

### Community 141 - "push/push_test.go"
Cohesion: 0.18
Nodes (12): Sender, New(), TestNewDisabled(), TestNewEnabledExplicitEmail(), TestNewEnabledFromEmailFallback(), TestSendDeliversAndReportsGone(), TestSendDisabledIsNoop(), TestSendEnabledDeliveryError() (+4 more)

## Knowledge Gaps
- **85 isolated node(s):** `Expense & Money Icons (banknote, wallet)`, `Group & Member Icons (users, user-plus)`, `Recurring Expense Icon (repeat)`, `Settings / Filter Icon (sliders)`, `Service` (+80 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 355 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **48 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Architecture` connect `Architecture` to `configuration.md`, `Group`?**
  _High betweenness centrality (0.147) - this node is a cross-community bridge._
- **Are the 182 inferred relationships involving `body()` (e.g. with `.stageRestore()` and `TestAdminActivityFilters()`) actually correct?**
  _`body()` has 182 INFERRED edges - model-reasoned connections that need verification._
- **What connects `Expense & Money Icons (banknote, wallet)`, `Group & Member Icons (users, user-plus)`, `Recurring Expense Icon (repeat)` to the rest of the system?**
  _85 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Server` be split into smaller, more focused modules?**
  _Cohesion score 0.1295442908346134 - nodes in this community are weakly interconnected._
- **Why does `Data model` connect `Group` to `rewire_test.go`, `Architecture`?**
  _High betweenness centrality (0.126) - this node is a cross-community bridge._
- **Are the 121 inferred relationships involving `newHarness()` (e.g. with `TestAdminActivityRequiresAdmin()` and `TestServiceWorkerSkipsPrivateResponses()`) actually correct?**
  _`newHarness()` has 121 INFERRED edges - model-reasoned connections that need verification._
- **Should `newTestService` be split into smaller, more focused modules?**
  _Cohesion score 0.06988120195667366 - nodes in this community are weakly interconnected._