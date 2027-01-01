#!/usr/bin/env bash
# pr-plan.sh: which legs of ci.yaml a run owes (openspec add-pr-workflow, R6
# and R7). Its pin: cmd/devtool/pr_plan_test.go.
#
# THE PLAN, no argument: `key=value` lines for $GITHUB_OUTPUT on stdout, the
# reasons on stderr.
#   EVENT_NAME=...   anything but pull_request (a push to main, a manual run)
#                    owes every leg, whatever the diff
#   RUN=false        scripts/ci-fast-path.sh's answer: a light push behind a
#                    green head owes nothing
# On a pull request it reads the WHOLE diff, on the merge commit GitHub checks
# out, from its first parent (main) to itself: what the squash will change on
# main. A diff it cannot read owes every Go and web leg. It exits non-zero,
# naming the cure, when the journeys the change owes are not stated.
#
# Other modes:
#   --readers-md     the root's *.md a Go test reads (ci-fast-path.sh asks)
#   --readers        the source readers: `<package dir> <Test>...` per line
#   --readers-run    run them, without the race detector
#   --journeys-run   one journey leg: JOURNEY_LINES holds its lines,
#                    `<file>.e2e.ts` or `<file>.e2e.ts :: <title filter>`
set -euo pipefail

# The root's *.md files a Go test reads: a change to one starts the readers.
READERS_MD="DEVELOPMENT.md"

# THE SOURCE READERS: the Go tests that read files outside their own package.
# A test that does and is not here fails TestPRPlanReaders, which prints the
# line to add.
readers() {
    cat <<'LIST'
cmd/devtool TestCIFastPathDryProofCases TestCIFastPathOpenSpec TestCIFastPathRenameFromGatedPathFailsClosed
cmd/devtool TestChangelogRestoreKeepsTaggedPrereleaseSections TestChangelogRestoreStopsOnAMissingTag
cmd/devtool TestClientImageDockerfileLaws TestClientImageDockerignoreKeepsTheBuildContext
cmd/devtool TestCliffParserBlocksAreIdentical TestCliffTemplatesRenderPullRequestsOnly
cmd/devtool TestCompileSlotNeverNests TestCompileSlotRefusals
cmd/devtool TestCompileSlotThirdTakerWaitsAndTakesReleasedFirst TestCompileSlotWithoutFlockRunsUnslotted
cmd/devtool TestDockerWorkflowBuildsTheClientImage TestDocsBuildRecipeCarriesTheColdSwitch
cmd/devtool TestDocsFreshnessProbeRefusals TestDocsShotsEnsureByContentAddress TestDocsShotsGate
cmd/devtool TestDocsShotsPullRequestLookupsOpenOnly TestDocsShotsPullRequestStepBranches
cmd/devtool TestDocsShotsRefreshPushLease TestDocsShotsRefusalNamesBothWays TestDocsShotsSelectorRule
cmd/devtool TestDocsShotsTableSelectorsPresent TestDocsShotsWorkflowPaths TestDryRunThroughMain
cmd/devtool TestEveryWebBuildAndCheckGoesThroughTheGate TestGateScriptsPipeNothingIntoQuietGrep
cmd/devtool TestGoModTidyAnswersNothing TestGofmtCleanTree TestGoreleaserReleaseKeys TestHelmChartCIJob
cmd/devtool TestHelmChartLetter TestHelmChartReleaseGuard TestJourneyCIShape TestJourneyCleanShards
cmd/devtool TestJourneyPlanBase TestJourneyPlanDoubt TestJourneyPlanPaths TestJourneyPortDefaults
cmd/devtool TestJourneyRecipeTouchFloors TestJourneyShardsBase TestJourneyShardsBounds TestJourneyShardsFailure
cmd/devtool TestJourneyShardsFiles TestJourneyShardsLeftover TestJourneyShardsMerged TestJourneyShardsOneRun
cmd/devtool TestJourneyWorldSeedApply TestJourneyWorldSeedMake TestJourneyWorldSeedRecipePort
cmd/devtool TestJourneyWorldSeedStale TestJustfileWebGatesCarryThePoolCap TestLanePortReadsTheManagedBlock
cmd/devtool TestLaneRecipes TestLaneWorkspaceNewProvisions TestLaneWorkspaceNewRefusesFirst
cmd/devtool TestLaneWorkspaceProvisionFailureIsNamed TestLaneWorkspaceProvisionIsIdempotent
cmd/devtool TestLaneWorkspaceReleaseNeverReaps TestLaneWorkspaceScriptNeverCalls
cmd/devtool TestLaneWorkspaceWorldStaleIsALine TestLicenceGateAllowlistIsTheCommittedFifteen
cmd/devtool TestLicenceGateLegAdmitsTheNamedLicence TestMainRunsTheWholeBattery
cmd/devtool TestNoTestBuildsAPathFromACompilerFileName TestOrgScopeLintReadsAStatementLargerThanAPipe
cmd/devtool TestPGSkipGuardAnotherWordingReportedGreen TestPGSkipGuardClosureReach
cmd/devtool TestPGSkipGuardExpectedLegRed TestPGSkipGuardMissingLogAndListRed
cmd/devtool TestPGSkipGuardSelfCheckOnTheRealCheckout TestPGSkipGuardServerSlice
cmd/devtool TestPGSkipGuardStorageSuiteLineIsNamed TestPGSkipGuardSweepShapeNewlineSeparated
cmd/devtool TestPGSkipGuardUnflaggedGreenWithCounts TestPGSkipGuardVocabularySkipRedUnderFlag
cmd/devtool TestPRPlanCIAggregator TestPRPlanCIShape TestPRPlanJourneyDeal TestPRPlanJourneyLeg
cmd/devtool TestPRPlanJourneyLists TestPRPlanJourneyReds TestPRPlanJourneys TestPRPlanReaderRules
cmd/devtool TestPRPlanReaders TestPRPlanReadersRun TestPRPlanRows TestPRPlanWholeDiff
cmd/devtool TestReleaseChecklistNamesTheQuietBoxRun TestReleaseCutRestoresEarlierPrereleaseSections
cmd/devtool TestReleaseWorkflowDockerJobBuildsTheClientImage TestReleaseWorkflowPublishJob TestReportFromState
cmd/devtool TestRunReportCommand TestSecurityWorkflowScansTheClientImage
cmd/devtool TestSeedScratchFailedRunLeavesNoDirectory TestSeedScratchInterruptedRunLeavesNoDirectory
cmd/devtool TestSeedScratchJourneyTailMovingTotalFails TestSeedScratchJourneyTailUnreadableReplyFailsAtOnce
cmd/devtool TestSeedScratchScriptsNameNoTmpPath TestSeedScratchTwoRunsAtOnceShareNoFile
cmd/devtool TestSlotChildrenCarryTheOOMScore TestTheBundleRecipeInstallsAndChecksNothing
cmd/devtool TestTheBundleScriptRunsNoTypeCheck TestTheEvidencePairScriptsBundleOnly
cmd/devtool TestTokenLintReadsADefinedTokenAsDefined TestTyposCountDriver TestTyposCountWithoutTheBinary
cmd/devtool TestVerifyReleaseAfterPublish TestVerifyReleaseBeforePublish TestVerifyReleaseUsage
cmd/devtool TestVocabularyGateWalksUntrackedFiles TestWaitOwnServerReadsAPidlessListenerAgain TestWebGateMemory
cmd/devtool TestWebGateMemoryFloor TestWebGateOneWebRunAndAGoGateBeside TestWebGateRefusesABadFloor
cmd/devtool TestWebGateWaitsForACompileSlotAndHoldsNoWebSlot TestWebTypesSeedApply
cmd/devtool TestWebTypesSeedApplyFromAClone TestWebTypesSeedApplyNeverMixesRecords TestWebTypesSeedMake
cmd/devtool TestWebWorkersScript TestWebWorkspaceNeverInstallsBeforeARun
cmd/devtool TestLaneBaseSeedAppliesAnEqualTreeAlone TestLaneBaseSeedMakeIsOfOneCleanCommit TestLanePRActsAsTheBotAlone TestLanePRApprove TestLanePRDisarm TestLanePRMerge TestLanePROpensTheDraft TestLanePRPushesOverHTTPSAsTheBot TestLaneSeedsKeepsEverySeedFresh TestLaneWorkspaceNewNamesItsSlowestStep TestLaneWorkspaceReleaseAfterASquash TestLaneWorkspaceStartsFromTheBaseBuild TestLaneWorkspaceTimeBox TestOnlyLanePRMergesOrSetsAStatus
cmd/gendocs-cli TestBareMdxMarkersGround TestCLICaptureAgainstFreshBinary TestConfigTableRenders
cmd/gendocs-cli TestGeneratedReferenceMDXMissingPageFails
cmd/gendocs-cli TestGeneratedReferenceMDXSkipsWhenTheToolchainIsAbsent
cmd/gendocs-cli TestGeneratedReferenceOracleRedsOnABareSlug TestGeneratedReferencesCompileAsMDX
cmd/gendocs-cli TestGeneratedReferencesHaveNoBareMarkers TestMdCell TestMdxProse
cmd/gendocs-cli TestRenderConfigEscapesASectionDescription TestRenderConfigEscapesTheTypeColumn
cmd/gendocs-cli TestSchemaProseRendersAsText
cmd/testo-client TestThinFlagSurfaceMatchesFat TestThinHelpAndVersion
cmd/testorama TestActionInputsMapToScriptFlags TestE2ECIUploadFailFast TestE2ECIUploadLive TestE2ECIUploadOnce
cmd/testorama TestE2ECIUploadWatchDuringContinuousWrites TestE2ECIUploadWatchRetriesDeadServer
cmd/testorama TestE2EHiddenAliasMatrix TestE2EMCPMetricSeries TestE2EMCPScopeEnforcement
cmd/testorama TestE2EMCPToolsAndDrillDown TestE2ERunAutodiscovery TestE2ETestResultsAndDefectDetail
cmd/testorama TestE2ETestoExitCodes TestE2ETestoMuteAndTriage TestE2ETestoNoColorEquality
cmd/testorama TestE2ETestoQueryFamily TestE2ETestoRunCaptureUnderEachWiring TestE2ETestoRunFinishFailsExitOne
cmd/testorama TestE2ETestoRunKeepsTheTerminal TestE2ETestoRunLiveFalseLane TestE2ETestoRunLiveUploadAndExitCode
cmd/testorama TestE2ETestoRunPipeGolden TestE2ETestoRunSIGTERMGracefulFinish
cmd/testorama TestE2ETestoRunSecondSignalAbortsGrace TestE2ETestoRunStorageSlowLineUnderTheFooter
cmd/testorama TestE2ETestoRunTerminalFallbacks TestE2ETestoRunTerminalFooter
cmd/testorama TestE2ETestoRunTerminalFooterFromBottomRow TestE2ETestoRunTerminalFreshRow
cmd/testorama TestE2ETestoRunTerminalNarrationUnderFooter TestE2ETestoRunTerminalResize
cmd/testorama TestE2ETestoRunTerminalRestoredWhenTheFinishFails TestE2ETestoRunTerminalSignalRestoration
cmd/testorama TestE2ETestoRunTerminalSilenceByFlagAndEnv TestE2ETestoRunTerminalStdoutUntouched
cmd/testorama TestE2ETestoRunTestRunRefReuseUpdatesExitCode TestE2EUpload TestE2EUploadExecutorMerge
cmd/testorama TestE2EUploadLeaseHandshake TestE2EUploadRefusesGuess TestE2EUploadURLHeaderEnv
cmd/testorama TestE2EUploadURLIncludeReport TestE2EUploadURLNoRefServerAssigned TestE2EUploadURLReport
cmd/testorama TestE2EUploadURLResumeZeroBatchFinish TestE2EWatchJournalRestart TestE2EWatchLive
cmd/testorama TestE2EWatchOnce TestE2EWatchSIGTERMMidBatch TestShippedBinaryOwnsTheSandboxWorkerArm
cmd/testorama-srv TestSrvClosureGuard TestSrvHealthcheckArm TestSrvJobsOneShotPG TestSrvPortBinding
cmd/testorama-srv TestSrvSandboxWorkerAdversarialList TestSrvSandboxWorkerEndsUnderItsLimits
cmd/testorama-srv TestSrvSandboxWorkerIsTheReExecdChild TestSrvSandboxWorkerSlotPercentiles
cmd/testorama-srv TestSrvSandboxWorkerTakesNoArguments TestSrvSandboxWorkerWarmSoak TestSrvSizeBudget
cmd/testorama-srv TestSrvSqliteRefused TestSrvStartupBudget TestSrvSurface TestSrvWorkerRoleRefused
internal/auth TestPasswordCostSetterHasNoProductionCaller
internal/blobledger TestBlobLedgerSingleOwner
internal/commands/full TestRepairUploadDuplicatesCmdContract
internal/config TestDocsExampleLoads TestSchemaGolden
internal/db TestMigrationsCoverAllStaticallyReferencedTables TestSqlcGeneratedIsCurrent
internal/db TestSqlcSchemaListIsTheSQLiteView
internal/ids TestOutboxInsertSitesMintTimeOrderedIds
internal/importfmt TestSynthesizedReportRoundTripsAsAllure3
internal/ingest TestPluginTransformActivationE2E
internal/live TestVolumeWatcherHeldBatchesVisible TestVolumeWatcherIngestsAndAutoFinishes
internal/live TestVolumeWatcherLeaseSingleWatcherAcrossReplicas TestVolumeWatcherMappingEditApplies
internal/live TestVolumeWatcherOversizeSkipsAndCounts TestVolumeWatcherQuarantinesMalformed
internal/live TestVolumeWatcherRefTemplateFromEnvFile TestVolumeWatcherScanCadencePollGated
internal/offline TestBootIngestsAndCloses TestExportCopiesAPackedAttachment
internal/offline TestExportDataFilesMatchGoldenContract TestExportMatchesReportMount
internal/offline TestExportWritesStaticReport TestListenServesAPIAndDocument TestListenerCloseSettlesItsServer
internal/offline TestScratchListenCancelledContextRefusesBind
internal/plugin TestHostExampleHelloRoundTrip TestProtocolDocsNotDrifted TestProtocolReferenceCompilesAsMDX
internal/plugin TestProtocolReferenceHasNoBareMarkers TestProtocolReferenceMDXMissingPageFails
internal/plugin TestProtocolReferenceMDXSkipsWhenTheToolchainIsAbsent TestRulesCapabilityInProtocolReference
internal/query TestCaseFieldsGolden TestNoPropertyTextCast
internal/reports TestAttachmentLiveAnswersTheStoreErrorsWhole TestAttachmentsFor TestETagMovesWithProperties
internal/reports TestETagMovesWithResults TestETagPropsStampNoDelimiterCollision TestFilteredSynthesis
internal/reports TestGoldenFetchContract TestGoldenTreeShapes TestHistoryEntriesOldestFirst
internal/reports TestHistoryEntriesRenderDates TestHistoryPolicies TestHistoryTrendShape
internal/reports TestLateAttachmentLinkageIsFresh TestP10DocumentOfTheContainerFedTest
internal/reports TestP10LiveReadFlagsOnceAndTheNextBuildMisses TestP7SynthesisMakesNoStorageCall
internal/reports TestP8TruthTable TestP8TruthTablePostgres TestP9MemoFollowsTheFlag
internal/reports TestP9MemoFollowsTheFlagPostgres TestP9PackRulesTruthTable TestP9PackRulesTruthTablePostgres
internal/reports TestPrunedAttachmentDegrades TestReportArtifactSeam TestResultSnapshotETag
internal/reports TestResultSnapshotGoldenContract TestResultSnapshotShape TestShellNoticeTokensSync
internal/reports TestSnapshotForMemoizes TestStagedBodyClassicArrayUnchanged TestStatusEmbeddedAndLinkModes
internal/reports TestVendoredNoticeIsGenerated TestVendoredVersionIsTheAppsComponentsVersion
internal/script TestWazeroStaysOutOfTheRootModule
internal/server TestAPIVersionFixtureGate TestAPIVersionFixtureGateRedsOnShapeChange
internal/server TestAccessStamp304AndMemoizedIT TestAccessStampBytePlanesIT TestAccessStampCloseFlushesIT
internal/server TestAccessStampHoldsTheSweepIT TestAccessStampListingMissDenialIT
internal/server TestAccessStampRefusedResultReadsIT TestAccessStampRunReadSurfacesIT
internal/server TestAsyncExportResultsAndCases TestAttachmentContentAddressingAndDedup
internal/server TestAttachmentParityViewerMount TestAttachmentReadCauseAbsentObject
internal/server TestAttachmentReadCauseAnotherError TestAttachmentReadCauseCallerLeft
internal/server TestAttachmentReadCauseCorruptAtTheOpen TestAttachmentReadCauseStorageDidNotAnswer
internal/server TestBatchUploadIdempotencyAndImplicitFinish TestBlobForeignOrgIs404
internal/server TestBlobSharedHashServesOnlyReferencingTenants TestCSVExportStreamAndJob
internal/server TestCaseLayerReconcileDrift TestClientRoutesDeepLinkReachable
internal/server TestClosedTestRunQuarantineCarriesBatchID TestConcurrentChangedContentUploadsVersioned
internal/server TestConcurrentIdenticalUploadsIdempotent TestConservationAcrossMutationPaths
internal/server TestDefectIssuesCrossOrgNoLeak TestDefectS0CrossOrgNoLeak
internal/server TestDeleteGroupOpenAPIDeclaresFilterCascadeAndDocsMatch TestDetailConditionalGetSeesLinkEdits
internal/server TestDiskCapAlarmRejectsIngest TestEffectiveSettingsReferenceDeclaresTheVersionLabel
internal/server TestEnvAllowlistSecretRefusalE2E TestExplicitTestRunUploadStaysLive
internal/server TestExternalRefRequired400WithGuidance TestFilesServingDisposition
internal/server TestFilesTraversalRefsRejected TestFinishedRunDataCaching TestForeignIDHiddenAndDeletedSweeps
internal/server TestForeignIDMatrixIT TestGatesHeartbeatTimeoutFinishPath TestHeartbeatKeepsTestRunAlive
internal/server TestHeartbeatRejectedOnFinishedTestRun TestHeartbeatTimeoutFinish
internal/server TestInternalKeysHiddenFromFiltersAndFacets TestJUnitSurefireFlakyFlag
internal/server TestJUnitUploadPropertiesAndStatuses TestKeyCreatedArtifactDocumentsBothFields
internal/server TestLeaseCarryingBatchStaysLive TestLeaseOutlivesBatchQuietPeriods TestLexBracedSkipsRegexes
internal/server TestLinkSchemeDropsRenderedOffenders TestLinkTemplatesCRUDAndValidationE2E
internal/server TestLinksYamlLayeringE2E TestLivePerResultAndExplicitFinish TestManualStorageDelete
internal/server TestOpenAPIGolden TestOrgsAttachmentRefOrgStampSweepSurvival TestOrgsCrossOrgExtendedSurfaces
internal/server TestOrgsCrossOrgGrantsAndVirtualsRefused TestOrgsCrossOrgRouteSweep TestOrgsLoginNoEnumeration
internal/server TestOrgsOwnProjectControlsGreen TestOrgsPATWildcardNeverCrossesOrgs
internal/server TestOrgsSpacesSettingsRoleLanesNoLeak TestOrgsStampCarryingLanesEnforced
internal/server TestOrgsUsageViewOrgBound TestP10ThroughTheServer TestP11ReportMountSnapshotRequests
internal/server TestParseErrorQuarantinePartialSuccessE2E TestPostgresConcurrentFirstSighting
internal/server TestPostgresParity TestPreviewFilterMatrixE2E TestProjectUploadLiveParam TestProjectsList
internal/server TestPropertiesMultiSourceRollup TestQuarantinedReplacementKeepsPriorVersionIndexed
internal/server TestQueriesRebindSweep TestQueryCaseCounters TestQueryCasesAndHistory TestQueryGroupBy
internal/server TestQueryGuards TestQueryPropertiesAndFacets TestQueryRSQLMalformed TestQueryRSQLMatrix
internal/server TestQueryResultsFilter TestQuerySuggest TestRBACEscalationLadder TestRBACGovernanceContentSplit
internal/server TestRBACInstanceMintIsAudited TestRBACLoginNoEnumerationDisabledMembership
internal/server TestRBACRouteTableRoleColumns TestRemoteImportAttachmentGate
internal/server TestRemoteImportBatchFilesNotSetInProduction TestRemoteImportCredentialMatrix
internal/server TestRemoteImportEnqueueSeamOneRun TestRemoteImportFinishSemantics
internal/server TestRemoteImportIdentityAllure3ShellExecutor TestRemoteImportJobE2E
internal/server TestRemoteImportSSRFDefaultDeny TestRemoteImportStatusBinding
internal/server TestRemoteImportURLUserinfoRefused TestRenderedLinksOnDetailAndReportE2E
internal/server TestRepoAbsentAndVirtualE2E TestRepoClearE2E TestRepoETagLawE2E TestRepoLinkPrecedenceE2E
internal/server TestRepoLinkReaderE2E TestRepoLinksBuiltPerProviderE2E TestRepoLinksEquivalenceE2E
internal/server TestRepoNoOutboundE2E TestRepoRefusalFamiliesE2E TestRepoRoundTripE2E
internal/server TestReportMountConfOnePolicyOneGuard TestReportSnapshotNegotiation
internal/server TestReportSnapshotOwnershipIsEnforced TestReportStatusAndLinkMode
internal/server TestReportStyleDataFilesUnderBothStyles TestReportStyleGuardCoversNamespace
internal/server TestReportStyleRoutingMatrix TestReportStyleSPAShellCSP
internal/server TestReportStyleTestoramaRootIsTheSPADocument TestReportViewerAttachmentTypeAllowlist
internal/server TestReportViewerAttachments TestReportViewerAuthBeforeBuild TestReportViewerDataFiles
internal/server TestReportViewerDimsFilteredSynthesis TestReportViewerFallbacks TestReportViewerGuard
internal/server TestReportViewerHeadlessBoot TestReportViewerOpenGuard TestReportViewerShell
internal/server TestReportViewerThirdPartyNotices TestReportViewerTraceNotice TestReportViewerTraversalRejected
internal/server TestResultAttachmentsAPI TestResultDocumentAPI TestResultDocumentAttachmentsAPI
internal/server TestResultDocumentAuthAdversarial TestResultDocumentHiddenRun TestResultDocumentWireGolden
internal/server TestResultViewerDataFiles TestResultViewerMisses TestResultViewerShell
internal/server TestResultViewerTreeLeafDataWalk TestReuploadChangedContentVersionsNotDoubleCounted
internal/server TestSSEProgressCoalescing TestSSERegistryEventsOnStream TestSSEResetFrameNameMatchesBothClients
internal/server TestSSEResumeReset TestSSEResumeResetAboveNewest TestSSEStreamAndResume
internal/server TestSSESubscriberStormUnderIngest TestSSETopicFiltering TestSavedFiltersCRUD
internal/server TestScheduleTickFiresImport TestSecuritySweepForeignProjectIsolation
internal/server TestSecurityTenancyMatrixPostgres TestSecurityUserContentCORSHandshake
internal/server TestSecurityUserContentCSPExtras TestSecurityUserContentCookieIsNotAuth
internal/server TestSecurityUserContentCrossDomainReplayRefused TestSecurityUserContentDefaultOff
internal/server TestSecurityUserContentEscapedPathNames TestSecurityUserContentExpiredRefused
internal/server TestSecurityUserContentHEADAndListing TestSecurityUserContentRedirectFollows
internal/server TestSecurityUserContentRedirectsSeam TestSecurityUserContentSignatureGrammar
internal/server TestSecurityUserContentTamperedPathRefused TestServiceRoleRunsCILane
internal/server TestServingCacheAttachmentClass TestServingCacheCDNFlag TestServingCachePropertyEditInvalidates
internal/server TestServingCacheReportLifecycleSwitch TestSettingsProjectVarsResolution TestShellPathDriftLaw
internal/server TestTestRunDetailAndDelta TestTrackerNameResolveOrgScopedGhostTwin
internal/server TestTransformFailClosedAbortsIndexing TestTransformFailOpenRecordsSkipFlag
internal/server TestUIPathsCoverConsumerSurfaces TestUIPathsSubsetOfGolden TestUIShell
internal/server TestUploadBatchStatusPerFile TestUploadLeaseBeginAndRefusalShapes TestUploadLeaseStartedEvent
internal/server TestVarsLifecycleE2E TestViewerCookie401AuditRow TestViewerCookieAttachmentHeaders
internal/server TestViewerCookieDeadRefusals TestViewerCookieExpiredSession TestViewerCookieHeaderWins
internal/server TestViewerCookieServesEveryMount TestViewerCookieStickyCacheInvariant
internal/server TestViewerCookieTenantGates TestViewerCookieWriteMethod TestWireCompression304StaysIdentity
internal/server TestWireCompressionFilesPlaneStaysIdentity TestZipUploadAndZipSlipSanitized
internal/storage TestFSBlobTraversalRejected TestNoPutIfAbsentDeclared
internal/testutil/cienv TestBidirectionalExactSetGuardOverProductDetectors
internal/testutil/wait TestZoneHNoProductFileImportsTestutil
internal/tui TestReportDataRealRoute
internal/version TestBinaryReportsVersion TestLdflagsInjectionEndToEnd
LIST
}

case "${1:-}" in
--readers-md)
    printf '%s\n' $READERS_MD
    exit 0
    ;;
--readers)
    readers
    exit 0
    ;;
esac

cd "$(dirname "$0")/.."

case "${1:-}" in
"") ;;
--readers-run)
    status=0
    while read -r pkg; do
        names=$(readers | awk -v p="$pkg" '$1 == p { for (i = 2; i <= NF; i++) print $i }' | paste -sd'|' -)
        echo "pr-plan: source readers of ./$pkg"
        go test -count=1 -timeout 15m -run "^($names)\$" "./$pkg" </dev/null || status=1
    done < <(readers | awk 'NF && !seen[$1]++ { print $1 }')
    exit "$status"
    ;;
--journeys-run)
    # Each leg's files run through scripts/journey-shards.sh on their own
    # server and freshly seeded world. The files without a filter share one
    # run; a filtered line is a run of its own, so its filter narrows its own
    # file alone and a line that runs no cell reds (journey-shards: a run with
    # no cell is RED).
    export JOURNEY_SHARDS_FRESH=1
    whole=()
    filtered=()
    while IFS= read -r line; do
        case "$line" in
        '') ;;
        *' :: '*) filtered+=("$line") ;;
        *) whole+=("$line") ;;
        esac
    done <<<"${JOURNEY_LINES:-}"
    if [ "$((${#whole[@]} + ${#filtered[@]}))" -eq 0 ]; then
        echo "pr-plan: --journeys-run with no line in JOURNEY_LINES" >&2
        exit 2
    fi
    status=0
    if [ "${#whole[@]}" -gt 0 ]; then
        bash scripts/journey-shards.sh 1 "${whole[@]}" </dev/null || status=1
    fi
    for line in "${filtered[@]}"; do
        bash scripts/journey-shards.sh 1 "${line%% :: *}" -- --grep "${line#* :: }" </dev/null || status=1
    done
    exit "$status"
    ;;
*)
    echo "usage: bash scripts/pr-plan.sh [--readers-md|--readers|--readers-run|--journeys-run]" >&2
    exit 2
    ;;
esac

READERS_MD="$READERS_MD" exec python3 - <<'PY'
import glob, json, os, re, subprocess, sys

SWEEP_SHARDS = 6
SERVER_SHARDS = 4
LIGHT_DIRS = ("openspec/", "_work/", "docs/")
# what the plan or a leg's split reads: every Go leg
EVERY_GO = {
    "go.mod", "go.sum", "justfile", ".github/workflows/ci.yaml",
    "scripts/pr-plan.sh", "scripts/ci-fast-path.sh", "scripts/journey-plan.sh",
    "scripts/go-sweep-shard.sh", "scripts/test-heavy.txt", "scripts/server-slow-it.txt",
}
JOURNEYS = "web/tests/journey/"
MAX_LEGS = 4
# too long to run whole on a pull request: they owe a title filter
HUGE = ("touch-floors.e2e.ts", "touch-floors-settings.e2e.ts")


def say(text):
    print("pr-plan: " + text, file=sys.stderr)


def red(text):
    print("::error::pr-plan: " + text, file=sys.stderr)
    sys.exit(1)


def out(*argv, env=None):
    return subprocess.run(argv, check=True, capture_output=True, text=True, env=env).stdout


def diff():
    """(status, old blob, new blob, path) of the merge commit against main."""
    if len(out("git", "rev-list", "--parents", "-n", "1", "HEAD").split()) != 3:
        raise ValueError("HEAD is not the pull request's merge commit")
    fields = out("git", "diff", "--no-renames", "--raw", "--abbrev=40", "-z", "HEAD^1", "HEAD").split("\0")
    changed = []
    for meta, path in zip(fields[0::2], fields[1::2]):
        _, _, old, new, status = meta.lstrip(":").split()
        changed.append((status, old, new, path))
    if not changed:
        raise ValueError("the diff is empty")
    return changed


def go_packages():
    root = os.getcwd()
    listed = out("go", "list", "-f", "{{.Dir}}", "./...").splitlines()
    return {os.path.relpath(d, root) for d in listed}


def naming(folder, packages):
    """The packages whose test files name the folder in a path."""
    pattern = re.compile(r"""["`](?:\./|\.\./)*""" + re.escape(folder) + r"""(?:/|["`])""")
    found = set()
    for pkg in packages:
        for path in glob.glob(os.path.join(glob.escape(pkg), "*_test.go")):
            with open(path, errors="replace") as f:
                if pattern.search(f.read()):
                    found.add(pkg)
                    break
    return found


def journey_lines(changed, paths, plan):
    """The journey files the pull request owes, each with its lines."""
    moved = {old for status, old, _, p in changed if status == "D" and os.path.basename(p) == "pr-checks.txt"}
    # a list the diff adds or changes; one the archive only moved states nothing new
    lists = [
        p for status, _, new, p in changed
        if status != "D" and os.path.basename(p) == "pr-checks.txt" and p.startswith("openspec/changes/") and new not in moved
    ]
    named, answered = {}, False
    for path in lists:
        for line in out("git", "show", "HEAD:" + path).splitlines():
            line = line.strip()
            if not line or line.startswith("#"):
                continue
            if line.startswith("none:"):
                if not line[len("none:"):].strip():
                    red(f"{path}: `none:` gives no reason")
                answered = True
                say(f"{path}: {line}")
                continue
            match = re.fullmatch(r"([A-Za-z0-9_.-]+\.e2e\.ts)(?:\s*::\s*(\S.*))?", line)
            if not match:
                red(f"{path}: `{line}` is not `<file>.e2e.ts`, `<file>.e2e.ts :: <title filter>` or `none: <reason>`")
            name, title = match.groups()
            if not os.path.isfile(JOURNEYS + name):
                red(f"{path}: names {name}, and there is no {JOURNEYS}{name}")
            named.setdefault(name, []).append(title)
    touched = [
        p[len(JOURNEYS):] for status, _, _, p in changed
        if status != "D" and p.startswith(JOURNEYS) and "/" not in p[len(JOURNEYS):] and p.endswith(".e2e.ts")
    ]
    asks = any(
        p.startswith("web/src/") or p == "web/scripts/demo-seed.sh" or (p.startswith(JOURNEYS) and not p.endswith(".e2e.ts"))
        for p in paths
    )
    if asks and not (named or touched or answered):
        red(
            "web/src or a file the journeys share changed and no journey file is touched or named: "
            "add openspec/changes/<change>/pr-checks.txt with one journey file a line "
            "(`<file>.e2e.ts :: <title filter>` narrows it), or the line `none: <reason>`"
        )
    lines = {}
    for name in sorted(set(named) | set(touched)):
        titles = named.get(name, [None])
        if name.startswith("viewerCookie"):
            plan["dogfood"] = True
            say(f"{name}: skips in the seeded world; e2e-dogfood runs it")
        elif name == "scale.e2e.ts":
            say(f"{name}: in no leg; it is run by hand (`just scale`)")
        elif None in titles:
            if name in HUGE:
                red(
                    f"{name} is too long to run whole on a pull request: name it in the change's pr-checks.txt "
                    f"with a title filter (`{name} :: <title>`)"
                )
            lines[name] = [name]
        else:
            lines[name] = [f"{name} :: {title}" for title in titles]
    return lines


def deal(lines):
    """Whole files on at most MAX_LEGS legs, the largest first on the lightest."""
    legs = [[0, []] for _ in range(min(MAX_LEGS, len(lines)))]
    size = {name: os.path.getsize(JOURNEYS + name) for name in lines}
    for name in sorted(lines, key=lambda n: (-size[n], n)):
        leg = min(legs, key=lambda l: l[0])
        leg[0] += size[name]
        leg[1] += lines[name]
    return [{"number": i + 1, "lines": "\n".join(leg[1])} for i, leg in enumerate(legs)]


def main():
    event = os.environ.get("EVENT_NAME", "")
    plan = {"web": False, "readers": False, "server": False, "dogfood": False}
    selected, every, lines = set(), False, {}

    if event != "pull_request":
        say(f"event '{event}': every leg, whatever the diff")
        plan.update(web=True, server=True, dogfood=True)
        every = True
    elif os.environ.get("RUN") == "false":
        say("the fast path: a light push behind a green head owes no leg")
    else:
        try:
            changed = diff()
        except (OSError, ValueError, subprocess.CalledProcessError) as err:
            say(f"the diff cannot be read ({err}): every Go and web leg")
            plan.update(web=True, readers=True, server=True, dogfood=True)
            every, changed = True, []
        paths = [c[3] for c in changed]
        readers_md = set(os.environ["READERS_MD"].split())
        folders, go_paths = set(), []
        for path in paths:
            root_md = "/" not in path and path.endswith(".md")
            if path.startswith(LIGHT_DIRS):
                continue
            if not root_md:
                plan["web"] = True
            if root_md and path not in readers_md:
                continue
            plan["readers"] = True
            if path in EVERY_GO:
                say(f"{path}: the plan or a leg's split reads it: every Go leg")
                every = True
                plan.update(server=True, dogfood=True)
            if path.endswith((".go", ".sql")) or path.startswith(("internal/", "cmd/")):
                go_paths.append(path)
                plan.update(server=True, dogfood=True)
            top = path.split("/")[0]
            if "/" in path and top not in ("web", "internal", "cmd"):
                folders.add(top)
            if path.startswith((JOURNEYS + "viewerCookie", JOURNEYS + "viewer-cookie")):
                plan["dogfood"] = True
        if go_paths or folders:
            packages = go_packages()
            for path in go_paths:
                d = os.path.dirname(path)
                while d and d not in packages:
                    d = os.path.dirname(d)
                if d:
                    selected.add(d)
            for folder in sorted(folders):
                found = naming(folder, packages)
                say(f"{folder}/: named by the tests of {' '.join(sorted(found)) or 'no package'}")
                selected |= found
        if selected:
            say("packages: " + " ".join(sorted(selected)))
        lines = journey_lines(changed, paths, plan) if changed else {}

    rows, heavy, shards, sweep = [], [], [], []
    if every or selected:
        rows = json.loads(out("bash", "scripts/go-sweep-shard.sh", "--heavy-json"))
    if every:
        heavy, shards = rows, list(range(1, SWEEP_SHARDS + 1))
    else:
        heavy = [r for r in rows if r in selected]
        plan["server"] = plan["server"] or "internal/server" in selected
        sweep = sorted(selected - set(rows) - {"internal/server"})
        if sweep:
            env = dict(os.environ, SWEEP_PACKAGES=" ".join(sweep))
            shards = json.loads(out("bash", "scripts/go-sweep-shard.sh", "--shards-json", str(SWEEP_SHARDS), env=env))

    legs = deal(lines)
    result = dict(plan)
    result.update(
        has_sweep=bool(shards),
        sweep_shards=shards,
        sweep_packages=" ".join(sweep),
        has_heavy=bool(heavy),
        heavy_json=heavy,
        expected_profiles=len(shards) + len(heavy) + (SERVER_SHARDS if plan["server"] else 0),
        has_journeys=bool(legs),
        journeys_json=legs,
    )
    for key, value in result.items():
        if not isinstance(value, str):
            value = json.dumps(value, separators=(",", ":"))
        print(f"{key}={value}")


main()
PY
